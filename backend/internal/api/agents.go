package api

import (
	"bytes"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/brief"
	"github.com/SwampPear/brood/backend/internal/catalog"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/mcp"
)

// onlyAgents lets in the agents brood launched: they carry the token, and no browser page does, since a page always sends an Origin and an agent never does.
func onlyAgents(workspace *app.Workspace, token string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		if request.Header.Get("Origin") != "" {
			write(writer, http.StatusForbidden, map[string]string{"error": "A page cannot reach brood's tools."})
			return
		}
		if token == "" || subtle.ConstantTimeCompare([]byte(request.PathValue("token")), []byte(token)) != 1 {
			write(writer, http.StatusNotFound, map[string]string{"error": "There are no tools here."})
			return
		}
		if _, err := workspace.ProjectDirOf(request.PathValue("project")); err != nil {
			writeFailure(writer, err)
			return
		}
		next.ServeHTTP(writer, request)
	})
}

func queryValue(value any) string {
	if text, isText := value.(string); isText {
		return text
	}
	encoded, _ := json.Marshal(value)
	return string(encoded)
}

// inProcess calls the server's own routes without leaving the process, so what the api tool does is what the route does, refusals and all.
func inProcess(handler http.Handler) mcp.Call {
	return func(method, route string, params map[string]any) (string, error) {
		target := url.URL{Path: route}
		var body io.Reader
		if method == http.MethodGet || method == http.MethodDelete {
			query := url.Values{}
			for key, value := range params {
				query.Set(key, queryValue(value))
			}
			target.RawQuery = query.Encode()
		} else {
			encoded, err := json.Marshal(params)
			if err != nil {
				return "", err
			}
			body = bytes.NewReader(encoded)
		}
		request := httptest.NewRequest(method, "http://127.0.0.1"+target.String(), body)
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		answer := recorder.Body.String()
		if recorder.Code >= http.StatusMultipleChoices {
			var refusal struct {
				Error string `json:"error"`
			}
			if json.Unmarshal(recorder.Body.Bytes(), &refusal) == nil && refusal.Error != "" {
				answer = refusal.Error
			}
			return "", errors.New(answer)
		}
		return answer, nil
	}
}

// shellEnv is what a new shell is born with: the brief in each form an agent takes it, and where brood's MCP tools are. A shell running an agent's default line gets the brief that names the tools, since that line connects them; a plain shell or a line the profile wrote gets the one that names the routes.
func shellEnv(workspace *app.Workspace, apiURL, mcpToken, project, dir, agentID, agentCommand string) map[string]string {
	surface := brief.Terminal
	if agent, known := config.AgentByID(agentID); known && agentCommand == agent.DefaultCommand {
		surface = brief.Agent
	}
	said := brief.Write(briefState(workspace, surface, apiURL, project, dir))
	mcpURL := apiURL + "/mcp/" + mcpToken + "/" + url.PathEscape(project)
	mcpConfig, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{"brood": map[string]string{"type": "http", "url": mcpURL}}})
	return map[string]string{
		"BROOD_BRIEF":      said,
		"BROOD_BRIEF_TOML": brief.TOMLString(said),
		"BROOD_BRIEF_MUSE": said + "\n\n" + brief.MuseClosing,
		"BROOD_MCP_URL":    mcpURL,
		"BROOD_MCP_CONFIG": string(mcpConfig),
	}
}

func briefState(workspace *app.Workspace, surface brief.Surface, apiURL, project, dir string) brief.State {
	home, _ := os.UserHomeDir()
	state := brief.State{
		Surface:    surface,
		API:        apiURL,
		Home:       home,
		Project:    &brief.Place{Name: project, Path: dir},
		Skills:     catalog.Skills(dir),
		Personas:   catalog.Personas(dir),
		Cwd:        dir,
		Tools:      mcp.ToolNames,
		ToolRoutes: mcp.Allowed,
	}
	if profile := workspace.Store.Config().Profile; profile != nil {
		state.Profile = *profile
	}
	repos, _ := workspace.Repos(dir)
	for _, name := range repos {
		if checkout, err := workspace.RootDirOf(project, app.RepoRoot(name)); err == nil {
			state.Repos = append(state.Repos, brief.Place{Name: name, Path: checkout})
		}
	}
	return state
}
