package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/watch"
)

const claudeTerminalAgent = "claude"

// NewAgents runs agents in shells no page watches, each filed with the broker as any terminal agent is, and tells the events socket whenever a run starts or ends.
func NewAgents(workspace *app.Workspace, shells *terminal.Shells, broker *a2a.Broker, events *watch.Hub, apiURL string) *agent.Runner {
	launch := func(project, session string, chosen agent.Agent, event agent.Event) error {
		said, err := json.Marshal(event)
		if err != nil {
			return err
		}
		opening, err := newShellFor(workspace, shellAsk{project: project, terminalAgent: chosen.TerminalAgent, root: app.ProjectRoot, model: chosen.Model, task: chosen.Instructions, event: string(said), apiURL: apiURL})
		if err != nil {
			return err
		}
		// Nobody is there to answer Claude Code's question whether it trusts the folder, which would hold the run until its time limit.
		if chosen.TerminalAgent == claudeTerminalAgent && workspace.ClaudeStateFile != "" {
			if err := agent.TrustForClaude(workspace.ClaudeStateFile, opening.dir); err != nil {
				return err
			}
		}
		// The shell exits with its agent and its status, so the run ends when the agent does, and fails when it does.
		if err := shells.Start(terminal.Request{Session: session, Dir: opening.dir, TerminalAgentCommand: opening.terminalAgentCommand + "; exit", TerminalAgentProgram: opening.card.TerminalAgent, Env: opening.env}); err != nil {
			return err
		}
		opening.card.ID = session
		broker.File(opening.token, opening.card)
		return nil
	}
	runner := agent.NewRunner(agent.Hooks{
		Launch:  launch,
		Finish:  shells.Finish,
		Changed: func() { events.Publish(watch.Event{Type: "agents"}) },
		Failed:  func(err error) { fmt.Fprintf(os.Stderr, "brood: agents: %s\n", err) },
	}, agent.TimeLimit, agent.IdleLimit)
	shells.OnStateChange(runner.StateChanged)
	shells.OnExit(runner.Exited)
	return runner
}

// openProjectOf is the open project's name and folder, which agents belong to.
func openProjectOf(workspace *app.Workspace) (name, dir string, err error) {
	open := workspace.Store.Config().OpenProjectName()
	if open == nil {
		return "", "", apperr.NotFoundf("No project is open.")
	}
	dir, err = workspace.ProjectDir()
	return *open, dir, err
}

// OpenProject answers the open project for the triggers, which passes over a moment with none.
func OpenProject(workspace *app.Workspace) func() (string, string, bool) {
	return func() (string, string, bool) {
		name, dir, err := openProjectOf(workspace)
		return name, dir, err == nil
	}
}

type agentsView struct {
	Agents []agent.Agent `json:"agents"`
	Runs   []agent.Run   `json:"runs"`
}

func agentRoutes(mux *http.ServeMux, workspace *app.Workspace, runner *agent.Runner) {
	mux.HandleFunc("GET /api/agents", answer(func(*http.Request) (agentsView, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return agentsView{}, err
		}
		agents, err := agent.List(dir)
		if err != nil {
			return agentsView{}, err
		}
		runs, err := runner.Runs(dir)
		return agentsView{Agents: agents, Runs: runs}, err
	}))
	mux.HandleFunc("POST /api/agents", withBody(func(body agent.Agent) (agent.Agent, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return agent.Agent{}, err
		}
		return agent.Create(dir, body)
	}))
	mux.HandleFunc("PUT /api/agents", withBody(func(body agent.Agent) (agent.Agent, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return agent.Agent{}, err
		}
		return agent.Write(dir, body)
	}))
	mux.HandleFunc("DELETE /api/agents", answer(func(request *http.Request) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, agent.Delete(dir, request.URL.Query().Get("name"))
	}))
	mux.HandleFunc("POST /api/agents/rename", withBody(func(body renaming) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, runner.Rename(dir, body.From, body.To)
	}))
	mux.HandleFunc("POST /api/agents/run", withBody(func(body named) (agent.Run, error) {
		project, dir, err := openProjectOf(workspace)
		if err != nil {
			return agent.Run{}, err
		}
		return runner.Run(project, dir, body.Name, agent.ManualEvent)
	}))
}
