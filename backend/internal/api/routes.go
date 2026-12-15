package api

import (
	"net/http"
	"os"

	"github.com/SwampPear/brood/backend/internal/a2a"
	"github.com/SwampPear/brood/backend/internal/agent"
	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/automation"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/extension"
	"github.com/SwampPear/brood/backend/internal/file"
	"github.com/SwampPear/brood/backend/internal/mcp"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/utils/apperr"
	"github.com/SwampPear/brood/backend/internal/utils/fs"
	"github.com/SwampPear/brood/backend/internal/watch"
)

type configView struct {
	Profile *string `json:"profile"`
	Project *string `json:"project"`
}

func viewOf(held config.Config) configView {
	return configView{Profile: held.Profile, Project: held.OpenProjectName()}
}

type named struct {
	Name string `json:"name"`
}

type located struct {
	Path string `json:"path"`
}

type projectCreate struct {
	Name   string `json:"name"`
	Parent string `json:"parent"`
}

type chosen struct {
	Path *string `json:"path"`
}

type defaultBranchChoice struct {
	Name   string `json:"name"`
	Branch string `json:"branch"`
}

type renaming struct {
	From string `json:"from"`
	To   string `json:"to"`
}

type profileUpdate struct {
	From string `json:"from"`
	app.ProfileChanges
}

type docCreate struct {
	Root string    `json:"root"`
	Path string    `json:"path"`
	Kind file.Kind `json:"kind"`
}

type docWrite struct {
	Project string `json:"project"`
	Root    string `json:"root"`
	Path    string `json:"path"`
	Text    string `json:"text"`
}

type docText struct {
	Text string `json:"text"`
}

type branchNamed struct {
	Root string `json:"root"`
	Name string `json:"name"`
}

type rooted struct {
	Root string `json:"root"`
}

type docMove struct {
	Root string `json:"root"`
	From string `json:"from"`
	To   string `json:"to"`
}

func asView(held config.Config, err error) (configView, error) { return viewOf(held), err }

// Routes serves the app, and its MCP tools under /mcp/<token>/<project> for the shells brood launches, each handed a token of its own and its project. The extensions' files sit in front of the app's routes, outside the origin checks, since a sandboxed extension page asks for them with the origin null.
func Routes(workspace *app.Workspace, shells *terminal.Shells, events *watch.Hub, broker *a2a.Broker, agents *agent.Runner, automations *automation.Runner, webOrigins []string, userDataDir string) http.Handler {
	return servingExtensionFiles(workspace, userDataDir, appRoutes(workspace, shells, events, broker, agents, automations, webOrigins, userDataDir))
}

func appRoutes(workspace *app.Workspace, shells *terminal.Shells, events *watch.Hub, broker *a2a.Broker, agents *agent.Runner, automations *automation.Runner, webOrigins []string, userDataDir string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", answer(func(*http.Request) (done, error) { return done{Ok: true}, nil }))

	mux.HandleFunc("GET /api/config", answer(func(*http.Request) (configView, error) { return viewOf(workspace.Store.Config()), nil }))

	mux.HandleFunc("GET /api/profiles", answer(func(*http.Request) (map[string][]config.Profile, error) {
		return map[string][]config.Profile{"profiles": workspace.Profiles()}, nil
	}))
	mux.HandleFunc("POST /api/profiles", withBody(func(profile config.Profile) (configView, error) { return asView(workspace.CreateProfile(profile)) }))
	mux.HandleFunc("PUT /api/profiles", withBody(func(body profileUpdate) (configView, error) {
		updated, err := workspace.UpdateProfile(body.From, body.ProfileChanges)
		if err == nil && body.Name != nil && *body.Name != body.From {
			broker.RenameProfile(body.From, *body.Name)
		}
		return asView(updated, err)
	}))
	mux.HandleFunc("DELETE /api/profiles", answer(func(request *http.Request) (configView, error) {
		return asView(workspace.DeleteProfile(request.URL.Query().Get("name")))
	}))
	mux.HandleFunc("POST /api/profiles/open", withBody(func(body named) (configView, error) { return asView(workspace.OpenProfile(body.Name)) }))

	mux.HandleFunc("GET /api/projects", answer(func(*http.Request) (map[string][]app.Project, error) {
		projects, err := workspace.Projects()
		return map[string][]app.Project{"projects": projects}, err
	}))
	mux.HandleFunc("POST /api/projects", withBody(func(body projectCreate) (configView, error) {
		return asView(workspace.CreateProject(body.Name, body.Parent))
	}))
	mux.HandleFunc("POST /api/projects/open", withBody(func(body named) (configView, error) { return asView(workspace.OpenProject(body.Name)) }))
	mux.HandleFunc("POST /api/projects/link", withBody(func(body located) (configView, error) { return asView(workspace.LinkProject(body.Path)) }))
	mux.HandleFunc("PUT /api/projects", withBody(func(body renaming) (configView, error) {
		renamed, err := workspace.RenameProject(body.From, body.To)
		if err == nil && body.From != body.To {
			err = extension.MoveProjectSettings(userDataDir, body.From, body.To)
		}
		return asView(renamed, err)
	}))
	mux.HandleFunc("DELETE /api/projects", answer(func(request *http.Request) (configView, error) {
		name := request.URL.Query().Get("name")
		deleted, err := workspace.DeleteProject(name)
		if err == nil {
			err = extension.MoveProjectSettings(userDataDir, name, "")
		}
		return asView(deleted, err)
	}))

	mux.HandleFunc("POST /api/folders/choose", answer(func(request *http.Request) (chosen, error) {
		userHome, err := os.UserHomeDir()
		if err != nil {
			return chosen{}, err
		}
		path, err := fs.SelectFolder(request.Context(), userHome)
		if path == "" {
			return chosen{}, err
		}
		return chosen{Path: &path}, err
	}))

	mux.HandleFunc("GET /api/tree", answer(func(*http.Request) (map[string][]app.RepoTree, error) {
		trees, err := workspace.Tree()
		return map[string][]app.RepoTree{"roots": trees}, err
	}))
	mux.HandleFunc("POST /api/repos", withBody(func(body app.RepoCreate) (app.RepoTree, error) { return workspace.CreateRepo(body) }))
	mux.HandleFunc("GET /api/repos/details", answer(func(request *http.Request) (app.RepoDetails, error) {
		return workspace.RepoDetails(request.URL.Query().Get("name"))
	}))
	mux.HandleFunc("PUT /api/repos/default-branch", withBody(func(body defaultBranchChoice) (app.RepoDetails, error) {
		return workspace.SetDefaultBranch(body.Name, body.Branch)
	}))
	mux.HandleFunc("PUT /api/repos", withBody(func(body renaming) (done, error) { return done{Ok: true}, workspace.RenameRepo(body.From, body.To) }))
	mux.HandleFunc("DELETE /api/repos", answer(func(request *http.Request) (done, error) {
		return done{Ok: true}, workspace.DeleteRepo(request.URL.Query().Get("name"))
	}))

	mux.HandleFunc("GET /api/doc", answer(func(request *http.Request) (docText, error) {
		query := request.URL.Query()
		docs, err := workspace.DocsOf(query.Get("project"))
		if err != nil {
			return docText{}, err
		}
		text, err := docs.OpenText(query.Get("root"), query.Get("path"))
		return docText{Text: text}, err
	}))
	mux.HandleFunc("GET /api/doc/image", func(writer http.ResponseWriter, request *http.Request) {
		if !fromBroodPage(request, webOrigins) {
			write(writer, http.StatusForbidden, map[string]string{"error": "Another site cannot load brood's images."})
			return
		}
		query := request.URL.Query()
		docs, err := workspace.DocsOf(query.Get("project"))
		if err != nil {
			writeFailure(writer, err)
			return
		}
		content, mimeType, err := docs.OpenImage(query.Get("root"), query.Get("path"))
		if err != nil {
			writeFailure(writer, err)
			return
		}
		writeImage(writer, content, mimeType)
	})
	mux.HandleFunc("PUT /api/doc", withBody(func(body docWrite) (done, error) {
		docs, err := workspace.DocsOf(body.Project)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, docs.SaveText(body.Root, body.Path, body.Text)
	}))
	mux.HandleFunc("POST /api/doc", withBody(func(body docCreate) (done, error) {
		docs, err := workspace.OpenDocs()
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, docs.CreateDoc(body.Root, body.Path, body.Kind)
	}))
	mux.HandleFunc("POST /api/doc/move", withBody(func(body docMove) (done, error) {
		docs, err := workspace.OpenDocs()
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, docs.MoveDoc(body.Root, body.From, body.To)
	}))
	mux.HandleFunc("DELETE /api/doc", answer(func(request *http.Request) (done, error) {
		docs, err := workspace.OpenDocs()
		if err != nil {
			return done{}, err
		}
		query := request.URL.Query()
		return done{Ok: true}, docs.DeleteDoc(query.Get("root"), query.Get("path"))
	}))

	mux.HandleFunc("GET /api/branches", answer(func(request *http.Request) (app.BranchList, error) {
		return workspace.Branches(request.URL.Query().Get("root"))
	}))
	mux.HandleFunc("POST /api/branches", withBody(func(body branchNamed) (app.BranchList, error) { return workspace.CreateBranch(body.Root, body.Name) }))
	mux.HandleFunc("POST /api/branches/open", withBody(func(body branchNamed) (app.BranchList, error) { return workspace.OpenBranch(body.Root, body.Name) }))
	mux.HandleFunc("DELETE /api/branches", answer(func(request *http.Request) (app.BranchList, error) {
		query := request.URL.Query()
		return workspace.DeleteWorktree(query.Get("root"), query.Get("name"))
	}))
	mux.HandleFunc("POST /api/branches/sleep", withBody(func(body branchNamed) (app.SleepResult, error) { return workspace.SleepWorktree(body.Root, body.Name) }))
	mux.HandleFunc("POST /api/branches/sleep-dormant", withBody(func(body rooted) (app.SleepResult, error) { return workspace.SleepDormant(body.Root) }))
	mux.HandleFunc("DELETE /api/branches/asleep", answer(func(request *http.Request) (app.BranchList, error) {
		query := request.URL.Query()
		return workspace.DiscardSetAside(query.Get("root"), query.Get("name"))
	}))

	mux.HandleFunc("GET /api/terminal-agents", answer(func(*http.Request) (map[string][]terminal.Agent, error) {
		return map[string][]terminal.Agent{"terminalAgents": terminal.Agents}, nil
	}))
	mux.HandleFunc("GET /api/terminals", answer(func(*http.Request) (map[string][]terminalState, error) {
		return map[string][]terminalState{"terminals": terminalStates(shells)}, nil
	}))
	mux.HandleFunc("GET /api/terminal", terminalSocket(workspace, shells, broker, webOrigins))
	mux.HandleFunc("GET /api/events", eventsSocket(events, webOrigins))
	mux.HandleFunc("DELETE /api/terminal", answer(func(request *http.Request) (map[string]bool, error) {
		session := request.URL.Query().Get("session")
		if session == "" {
			return nil, apperr.Invalidf("Say which session to close.")
		}
		return map[string]bool{"closed": shells.Finish(session)}, nil
	}))
	extensionRoutes(mux, workspace, userDataDir)
	modelRoutes(mux, userDataDir)
	mux.Handle("/mcp/{token}/{project}", onlyTerminalAgents(workspace, broker, mcp.Handler(workspace, broker, inProcess(mux), handOffOf(broker, agents), askPersonOf(broker, agents))))
	a2aRoutes(mux, workspace, broker, handOffOf(broker, agents), askPersonOf(broker, agents))
	agentRoutes(mux, workspace, agents)
	automationRoutes(mux, workspace, broker, automations)
	connectorRoutes(mux)
	return onlyLoopback(onlyKnownOrigins(webOrigins, allowOrigins(webOrigins, refreshingWatches(events, mux))))
}
