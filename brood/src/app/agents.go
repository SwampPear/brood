package app

import (
	"crypto/rand"

	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// The project whose agents a page asks for.
type AgentsAsked struct {
	Project string `json:"project"` // the project's folder
}

// An agent of a project to run.
type AgentAsked struct {
	Project string `json:"project"` // the project's folder
	Name    string `json:"name"`
}

// A project's agents, by name, and the runs made of them, newest first.
type Agents struct {
	Agents []agents.Agent `json:"agents"`
	Runs   []agents.Run   `json:"runs"`
}

// Returns a project's agents and their runs.
func (a *App) Agents(_ users.User, asked AgentsAsked) (Agents, error) {
	if _, err := a.knownProject(asked.Project); err != nil {
		return Agents{}, err
	}
	found, err := agents.ReadAll(asked.Project)
	if err != nil {
		return Agents{}, err
	}
	runs, err := a.runner.Runs(asked.Project)
	if err != nil {
		return Agents{}, err
	}

	return Agents{Agents: found, Runs: runs}, nil
}

// Runs an agent of a project by hand, in a shell of its own in the project's folder that nobody watches, as the user's open profile runs its terminal agent. Stopping one is ending its shell.
func (a *App) RunAgent(user users.User, asked AgentAsked) (agents.Run, error) {
	if _, err := a.knownProject(asked.Project); err != nil {
		return agents.Run{}, err
	}
	run, _, err := a.startAgent(user, asked.Project, asked.Name, agents.Cause{})

	return run, err
}

// Runs an agent of a project brood knows for this cause, as the user's open profile runs its terminal agent, and returns its run and what says how it ended.
func (a *App) startAgent(user users.User, projectFolder, name string, cause agents.Cause) (agents.Run, <-chan agents.Run, error) {
	// run it in a shell born with a token of its own for brood's tools
	token := rand.Text()
	var opened terminal.Opening
	run, ended, err := a.runner.Run(projectFolder, name, cause, func(agent agents.Agent, _ string) (terminal.Opening, error) {
		opening, err := a.unattendedShell(user, projectFolder, agent, cause, token)
		opened = opening

		return opening, err
	})

	// file its card
	if err == nil {
		a.fileCard(token, run.Session, user, opened)
	}

	return run, ended, err
}

// Returns the shell an agent's run opens: in the project's folder, born with the brief of a run nobody watches and with the agent's model and its task, which ends with the cause, and running its terminal agent's line with both.
func (a *App) unattendedShell(user users.User, projectFolder string, agent agents.Agent, cause agents.Cause, token string) (terminal.Opening, error) {
	opening, err := a.newShell(user, TerminalAsked{Project: projectFolder, Agent: agent.TerminalAgent})
	if err != nil {
		return terminal.Opening{}, err
	}
	environment, err := a.briefEnvironment(user, opening, true)
	if err != nil {
		return terminal.Opening{}, err
	}
	environment = append(environment, toolsEnvironment(a.url, token)...)
	opening.Command, opening.Env = agents.CommandFor(opening.Command, agent, cause, environment)

	return opening, nil
}

// Ends an agent's run on its word, and tells it so.
func (c agentCaller) handOff(said agents.HandOff) (string, error) {
	session, _, err := c.seat.Caller()
	if err != nil {
		return "", err
	}
	if err := c.app.runner.HandOff(session, said); err != nil {
		return "", err
	}

	return "Handed off. Your run is over, and brood is closing this terminal.", nil
}
