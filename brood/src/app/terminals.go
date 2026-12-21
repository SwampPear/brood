package app

import (
	"crypto/rand"

	"github.com/SwampPear/brood/brood/src/lib/project"
	"github.com/SwampPear/brood/brood/src/lib/terminal"
	"github.com/SwampPear/brood/brood/src/lib/users"
	"github.com/SwampPear/brood/brood/src/lib/utils/failure"
)

// The shell a page asks for, and what a new one opens as.
type TerminalAsked struct {
	Session string `json:"session"`
	Project string `json:"project"`     // the project's folder
	Root    string `json:"root"`        // the notes when unsaid
	Agent   string `json:"agent"`       // a terminal agent's id, or none
	Cols    uint16 `json:"cols,string"` // how large the page shows it
	Rows    uint16 `json:"rows,string"`
	Dark    bool   `json:"dark,string"`
}

// A shell to end, named by its session.
type TerminalSession struct {
	Session string `json:"session"`
}

// Whether there was a shell to end.
type TerminalFinished struct {
	Closed bool `json:"closed"`
}

// Returns the running shells. Every user sees them all.
func (a *App) Terminals(_ users.User, _ struct{}) ([]terminal.Listed, error) {
	return a.shells.List(), nil
}

// Ends a shell, and answers whether there was one.
func (a *App) FinishTerminal(_ users.User, finished TerminalSession) (TerminalFinished, error) {
	return TerminalFinished{Closed: a.shells.Finish(finished.Session)}, nil
}

// Hands a page the shell it asked for. One already running answers whatever became of its project and its agent since: only a new one needs them.
func (a *App) attachShell(user users.User, asked TerminalAsked) (*terminal.Attached, error) {
	size := terminal.Size{Cols: asked.Cols, Rows: asked.Rows}
	if a.shells.Holds(asked.Session) {
		return a.shells.Attach(asked.Session, size, nil)
	}

	// say what a new one is born with: the brief, and a token of its own for brood's tools
	opening, err := a.newShell(user, asked)
	if err != nil {
		return nil, err
	}
	opening.Env, err = a.briefEnvironment(user, opening, false)
	if err != nil {
		return nil, err
	}
	token := rand.Text()
	opening.Env = append(opening.Env, toolsEnvironment(a.url, token)...)

	// open it, and file its card unless another page opened the session first
	attached, err := a.shells.Attach(asked.Session, size, &opening)
	if err == nil && !attached.Resumed {
		a.fileCard(token, asked.Session, user, opening)
	}

	return attached, err
}

// Returns where a new shell starts and what it runs: in the folder of a root of a project brood knows, as the line the user's open profile wrote for its agent, or the agent's default.
func (a *App) newShell(user users.User, asked TerminalAsked) (terminal.Opening, error) {
	// find the folder
	config, err := a.knownProject(asked.Project)
	if err != nil {
		return terminal.Opening{}, err
	}
	root := asked.Root
	if root == "" {
		root = project.ProjectRoot
	}
	folder, err := project.RootFolder(asked.Project, root)
	if err != nil {
		return terminal.Opening{}, err
	}
	opening := terminal.Opening{Project: asked.Project, Folder: folder, Agent: asked.Agent, Dark: asked.Dark}
	if asked.Agent == "" {
		return opening, nil
	}

	// find the agent's command
	agent, known := terminal.AgentByID(asked.Agent)
	if !known {
		return terminal.Opening{}, failure.NotFound("there is no terminal agent named %s", asked.Agent)
	}
	opening.Command = agent.DefaultCommand
	if open := config.OpenProfileOf(user.Name); open != nil {
		for _, profile := range config.Profiles {
			if written, has := profile.TerminalAgentCommands[asked.Agent]; has && profile.Name == *open {
				opening.Command = written
			}
		}
	}

	return opening, nil
}
