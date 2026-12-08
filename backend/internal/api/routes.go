package api

import (
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"slices"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/apperr"
	"github.com/SwampPear/brood/backend/internal/chooser"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/mcp"
	"github.com/SwampPear/brood/backend/internal/terminal"
	"github.com/SwampPear/brood/backend/internal/tree"
	"github.com/SwampPear/brood/backend/internal/watch"
)

type configView struct {
	Profile        *string  `json:"profile"`
	Project        *string  `json:"project"`
	RecentProjects []string `json:"recentProjects"`
}

func viewOf(held config.Config) configView {
	return configView{Profile: held.Profile, Project: held.Project, RecentProjects: held.RecentProjects}
}

type named struct {
	Name string `json:"name"`
}

type located struct {
	Path string `json:"path"`
}

// projectCreate names a new project and, when it is not to be in the projects home, the folder to make it in.
type projectCreate struct {
	Name   string `json:"name"`
	Parent string `json:"parent"`
}

type chosen struct {
	Path *string `json:"path"`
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
	Kind tree.Kind `json:"kind"`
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

type docMove struct {
	Root string `json:"root"`
	From string `json:"from"`
	To   string `json:"to"`
}

func statusOf(kind apperr.Kind) int {
	switch kind {
	case apperr.Invalid:
		return http.StatusBadRequest
	case apperr.NotFound:
		return http.StatusNotFound
	case apperr.Taken:
		return http.StatusConflict
	default:
		return http.StatusInternalServerError
	}
}

func write(writer http.ResponseWriter, status int, body any) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	json.NewEncoder(writer).Encode(body)
}

func writeFailure(writer http.ResponseWriter, err error) {
	var refusal *apperr.Error
	if errors.As(err, &refusal) {
		write(writer, statusOf(refusal.Kind), map[string]string{"error": refusal.Message})
		return
	}
	write(writer, http.StatusInternalServerError, map[string]string{"error": err.Error()})
}

func answer[T any](handle func(request *http.Request) (T, error)) http.HandlerFunc {
	return func(writer http.ResponseWriter, request *http.Request) {
		body, err := handle(request)
		if err != nil {
			writeFailure(writer, err)
			return
		}
		write(writer, http.StatusOK, body)
	}
}

func decode[T any](request *http.Request) (T, error) {
	var body T
	if err := json.NewDecoder(request.Body).Decode(&body); err != nil {
		return body, apperr.Invalidf("The request body is not the JSON this route takes.")
	}
	return body, nil
}

func withBody[T, R any](handle func(body T) (R, error)) http.HandlerFunc {
	return answer(func(request *http.Request) (R, error) {
		body, err := decode[T](request)
		if err != nil {
			var none R
			return none, err
		}
		return handle(body)
	})
}

func asView(held config.Config, err error) (configView, error) { return viewOf(held), err }

type done struct {
	Ok bool `json:"ok"`
}

// Routes serves the app, and its MCP tools under /mcp/<mcpToken>/<project> for the agents brood launches, whose shells are handed the token and their project.
func Routes(workspace *app.Workspace, shells *terminal.Shells, events *watch.Hub, webOrigins []string, mcpToken string) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", answer(func(*http.Request) (done, error) { return done{Ok: true}, nil }))

	mux.HandleFunc("GET /api/config", answer(func(*http.Request) (configView, error) { return viewOf(workspace.Store.Config()), nil }))

	mux.HandleFunc("GET /api/profiles", answer(func(*http.Request) (map[string][]config.Profile, error) {
		return map[string][]config.Profile{"profiles": workspace.Store.Config().Profiles}, nil
	}))
	mux.HandleFunc("POST /api/profiles", withBody(func(profile config.Profile) (configView, error) { return asView(workspace.CreateProfile(profile)) }))
	mux.HandleFunc("PUT /api/profiles", withBody(func(body profileUpdate) (configView, error) {
		return asView(workspace.UpdateProfile(body.From, body.ProfileChanges))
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
		return asView(workspace.CreateProjectIn(body.Name, body.Parent))
	}))
	mux.HandleFunc("POST /api/projects/open", withBody(func(body named) (configView, error) { return asView(workspace.OpenProject(body.Name)) }))
	mux.HandleFunc("POST /api/projects/link", withBody(func(body located) (configView, error) { return asView(workspace.LinkProject(body.Path)) }))
	mux.HandleFunc("PUT /api/projects", withBody(func(body renaming) (configView, error) { return asView(workspace.RenameProject(body.From, body.To)) }))
	mux.HandleFunc("DELETE /api/projects", answer(func(request *http.Request) (configView, error) {
		return asView(workspace.DeleteProject(request.URL.Query().Get("name")))
	}))

	mux.HandleFunc("POST /api/folders/choose", answer(func(request *http.Request) (chosen, error) {
		path, err := chooser.Folder(request.Context(), workspace.HomeDir)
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
	mux.HandleFunc("PUT /api/doc", withBody(func(body docWrite) (done, error) {
		docs, err := workspace.DocsOf(body.Project)
		if err != nil {
			return done{}, err
		}
		return done{Ok: true}, docs.SaveText(body.Root, body.Path, body.Text)
	}))
	mux.HandleFunc("GET /api/branches", answer(func(request *http.Request) (app.BranchList, error) {
		return workspace.Branches(request.URL.Query().Get("root"))
	}))
	mux.HandleFunc("POST /api/branches", withBody(func(body branchNamed) (app.BranchList, error) { return workspace.CreateBranch(body.Root, body.Name) }))
	mux.HandleFunc("POST /api/branches/open", withBody(func(body branchNamed) (app.BranchList, error) { return workspace.OpenBranch(body.Root, body.Name) }))
	mux.HandleFunc("DELETE /api/branches", answer(func(request *http.Request) (app.BranchList, error) {
		return workspace.RemoveBranch(request.URL.Query().Get("root"), request.URL.Query().Get("name"))
	}))
	mux.HandleFunc("POST /api/doc", withBody(func(body docCreate) (done, error) {
		return done{Ok: true}, workspace.CreateDoc(body.Root, body.Path, body.Kind)
	}))
	mux.HandleFunc("POST /api/doc/move", withBody(func(body docMove) (done, error) {
		return done{Ok: true}, workspace.MoveDoc(body.Root, body.From, body.To)
	}))
	mux.HandleFunc("DELETE /api/doc", answer(func(request *http.Request) (done, error) {
		query := request.URL.Query()
		return done{Ok: true}, workspace.DeleteDoc(query.Get("root"), query.Get("path"))
	}))

	mux.HandleFunc("DELETE /api/data", answer(func(*http.Request) (configView, error) { return asView(workspace.DeleteAllData()) }))
	mux.HandleFunc("GET /api/agents", answer(func(*http.Request) (map[string][]config.Agent, error) {
		return map[string][]config.Agent{"agents": config.Agents}, nil
	}))
	mux.HandleFunc("GET /api/terminal", terminalSocket(workspace, shells, webOrigins, mcpToken))
	mux.HandleFunc("GET /api/events", eventsSocket(events, webOrigins))
	mux.HandleFunc("DELETE /api/terminal", answer(func(request *http.Request) (map[string]bool, error) {
		session := request.URL.Query().Get("session")
		if session == "" {
			return nil, apperr.Invalidf("Say which session to close.")
		}
		return map[string]bool{"closed": shells.Finish(session)}, nil
	}))
	mux.Handle("/mcp/{token}/{project}", onlyAgents(workspace, mcpToken, mcp.Handler(workspace, inProcess(mux))))
	return onlyLoopback(allowOrigins(webOrigins, refreshingWatches(events, mux)))
}

// refreshingWatches has the watcher catch up with whatever a request changed before its answer goes out.
func refreshingWatches(events *watch.Hub, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		next.ServeHTTP(writer, request)
		if request.Method != http.MethodGet {
			events.Refresh()
		}
	})
}

// A page whose name was pointed at 127.0.0.1 after it loaded reaches this server under its own name, and same-origin rules then let it read every answer and open a shell.
func onlyLoopback(next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		hostname := request.Host
		if host, _, err := net.SplitHostPort(request.Host); err == nil {
			hostname = host
		}
		if hostname != "localhost" && !isLoopbackIP(hostname) {
			write(writer, http.StatusForbidden, map[string]string{"error": "This server answers only to localhost."})
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func isLoopbackIP(hostname string) bool {
	ip := net.ParseIP(hostname)
	return ip != nil && ip.IsLoopback()
}

func allowOrigins(webOrigins []string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		origin := request.Header.Get("Origin")
		if origin != "" && slices.Contains(webOrigins, origin) {
			writer.Header().Set("Access-Control-Allow-Origin", origin)
			writer.Header().Set("Vary", "Origin")
			if request.Method == http.MethodOptions {
				writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
				writer.Header().Set("Access-Control-Allow-Headers", "Content-Type")
				writer.WriteHeader(http.StatusNoContent)
				return
			}
		}
		next.ServeHTTP(writer, request)
	})
}
