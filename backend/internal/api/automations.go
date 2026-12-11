package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/automation"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/trust"
	"github.com/SwampPear/brood/backend/internal/watch"
)

const claudeTerminalAgent = "claude"

// NewAutomations runs automations in shells no page watches, each filed with the broker as any agent is, and tells the events socket whenever a run starts or ends.
func NewAutomations(workspace *app.Workspace, shells *terminal.Shells, broker *a2a.Broker, events *watch.Hub, apiURL string) *automation.Runner {
	launch := func(project, session string, chosen automation.Automation, event automation.Event) error {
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
			if err := trust.Claude(workspace.ClaudeStateFile, opening.dir); err != nil {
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
	runner := automation.NewRunner(automation.Hooks{
		Launch:  launch,
		Finish:  shells.Finish,
		Changed: func() { events.Publish(watch.Event{Type: "automations"}) },
		Failed:  func(err error) { fmt.Fprintf(os.Stderr, "brood: automations: %s\n", err) },
	}, automation.TimeLimit, automation.IdleLimit)
	shells.OnStateChange(runner.StateChanged)
	shells.OnExit(runner.Exited)
	return runner
}

// openProjectOf is the open project's name and folder, which automations belong to.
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

type automationsView struct {
	Automations []automation.Automation `json:"automations"`
	Runs        []automation.Run        `json:"runs"`
}

func automationRoutes(mux *http.ServeMux, workspace *app.Workspace, runner *automation.Runner) {
	mux.HandleFunc("GET /api/automations", answer(func(*http.Request) (automationsView, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return automationsView{}, err
		}
		automations, err := automation.List(dir)
		if err != nil {
			return automationsView{}, err
		}
		runs, err := runner.Runs(dir)
		return automationsView{Automations: automations, Runs: runs}, err
	}))
	mux.HandleFunc("POST /api/automations", withBody(func(body automation.Automation) (automation.Automation, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return automation.Automation{}, err
		}
		return automation.Create(dir, body)
	}))
	mux.HandleFunc("PUT /api/automations", withBody(func(body automation.Automation) (automation.Automation, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return automation.Automation{}, err
		}
		return automation.Write(dir, body)
	}))
	mux.HandleFunc("DELETE /api/automations", answer(func(request *http.Request) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, automation.Delete(dir, request.URL.Query().Get("name"))
	}))
	mux.HandleFunc("POST /api/automations/rename", withBody(func(body renaming) (done, error) {
		_, dir, err := openProjectOf(workspace)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, runner.Rename(dir, body.From, body.To)
	}))
	mux.HandleFunc("POST /api/automations/run", withBody(func(body named) (automation.Run, error) {
		project, dir, err := openProjectOf(workspace)
		if err != nil {
			return automation.Run{}, err
		}
		return runner.Run(project, dir, body.Name, automation.ManualEvent)
	}))
}
