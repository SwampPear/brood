package app

import (
	"github.com/SwampPear/brood/brood/src/lib/agents"
	"github.com/SwampPear/brood/brood/src/lib/automations"
	"github.com/SwampPear/brood/brood/src/lib/users"
)

// The project whose automations a page asks for.
type AutomationsAsked struct {
	Project string `json:"project"` // the project's folder
}

// An automation of a project to run, or to stop.
type AutomationAsked struct {
	Project string `json:"project"` // the project's folder
	Name    string `json:"name"`
}

// An automation as a page is shown it.
type AutomationListed struct {
	automations.Automation
	Notice *string `json:"notice"` // why nothing on GitHub starts it, though it can be run by hand
}

// A project's automations, by name, and the runs made of them, newest first.
type Automations struct {
	Automations []AutomationListed `json:"automations"`
	Runs        []automations.Run  `json:"runs"`
}

// Returns a project's automations and their runs.
func (a *App) Automations(_ users.User, asked AutomationsAsked) (Automations, error) {
	if _, err := a.knownProject(asked.Project); err != nil {
		return Automations{}, err
	}
	found, err := automations.ReadAll(asked.Project)
	if err != nil {
		return Automations{}, err
	}
	runs, err := a.automations.Runs(asked.Project)
	if err != nil {
		return Automations{}, err
	}

	listed := []AutomationListed{}
	for _, automation := range found {
		listed = append(listed, AutomationListed{Automation: automation, Notice: a.triggers.Notice(asked.Project, automation.Name)})
	}

	return Automations{Automations: listed, Runs: runs}, nil
}

// Runs an automation of a project by hand, from all of its triggers, each step's agent as the user's open profile runs its terminal agent.
func (a *App) RunAutomation(user users.User, asked AutomationAsked) (automations.Run, error) {
	if _, err := a.knownProject(asked.Project); err != nil {
		return automations.Run{}, err
	}

	return a.automations.Run(asked.Project, asked.Name, nil, a.agentStarterFor(user))
}

// Ends a project's run of an automation: its steps not started are skipped, and the shells of those going are ended.
func (a *App) StopAutomation(_ users.User, asked AutomationAsked) (struct{}, error) {
	return struct{}{}, a.automations.Stop(asked.Project, asked.Name)
}

// Returns what starts an automation's step as a run of its agent, in a project brood knows, as the user's open profile runs its terminal agent.
func (a *App) agentStarterFor(user users.User) automations.StartAgent {
	return func(projectFolder, name string, cause agents.Cause) (agents.Run, <-chan agents.Run, error) {
		if _, err := a.knownProject(projectFolder); err != nil {
			return agents.Run{}, nil, err
		}

		return a.startAgent(user, projectFolder, name, cause)
	}
}

// Returns the folder of the open project, or nothing when none is open.
func (a *App) openProjectNow() string {
	if open := a.state.Config().OpenProject; open != nil {
		return *open
	}

	return ""
}
