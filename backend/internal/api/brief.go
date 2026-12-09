package api

import (
	"encoding/json"
	"net/url"
	"os"

	"github.com/SwampPear/brood/backend/internal/app"
	"github.com/SwampPear/brood/backend/internal/brief"
	"github.com/SwampPear/brood/backend/internal/catalog"
	"github.com/SwampPear/brood/backend/internal/config"
	"github.com/SwampPear/brood/backend/internal/home"
	"github.com/SwampPear/brood/backend/internal/mcp"
)

// shellPlace is where a new shell stands: the project it opened in and that project's folder, the folder the shell works in, which is a checkout's when it opened in one, and the token its MCP URL carries.
type shellPlace struct {
	apiURL     string
	token      string
	project    string
	projectDir string
	cwd        string
}

// shellEnv is what a new shell is born with: the brief in each form an agent takes it, and where brood's MCP tools are. An agent among the others gets the brief that names the tools, since its default line connects them; a plain shell or a line the profile wrote gets the one that names the routes. Mother's shell alone is handed the passphrase.
func shellEnv(workspace *app.Workspace, place shellPlace, part brief.Part, motherPassphrase string) map[string]string {
	surface := brief.Terminal
	if part != brief.Alone {
		surface = brief.Agent
	}
	state := briefState(workspace, surface, place.apiURL, place.project, place.projectDir, place.cwd)
	state.Part = part
	said := brief.Write(state)
	mcpURL := place.apiURL + "/mcp/" + place.token + "/" + url.PathEscape(place.project)
	mcpConfig, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{"brood": map[string]string{"type": "http", "url": mcpURL}}})
	env := map[string]string{
		"BROOD_BRIEF":      said,
		"BROOD_BRIEF_TOML": brief.TOMLString(said),
		"BROOD_BRIEF_MUSE": said + "\n\n" + brief.MuseClosing,
		"BROOD_MCP_URL":    mcpURL,
		"BROOD_MCP_CONFIG": string(mcpConfig),
	}
	if part == brief.Mother {
		env["BROOD_MOTHER_PASSPHRASE"] = motherPassphrase
	}
	return env
}

// partOf is the part a new shell plays among the agents: an agent running its default line is one, since that line connects the tools and the brief tells it how to use them.
func partOf(agentID, agentCommand string, mother bool) brief.Part {
	agent, known := config.AgentByID(agentID)
	switch {
	case !known || agentCommand != agent.DefaultCommand:
		return brief.Alone
	case mother:
		return brief.Mother
	}
	return brief.Worker
}

func briefState(workspace *app.Workspace, surface brief.Surface, apiURL, project, dir, cwd string) brief.State {
	userHome, _ := os.UserHomeDir()
	state := brief.State{
		Surface:    surface,
		API:        apiURL,
		Home:       userHome,
		Project:    &brief.Place{Name: project, Path: dir},
		Skills:     catalog.Skills(dir),
		Personas:   catalog.Personas(dir),
		Cwd:        cwd,
		Tools:      mcp.ToolNames,
		ToolRoutes: mcp.Allowed,
	}
	if profile := workspace.Store.Config().Profile; profile != nil {
		state.Profile = *profile
	}
	repos, _ := home.Repos(dir)
	for _, name := range repos {
		if checkout, err := workspace.RootDirOf(project, app.RepoRoot(name)); err == nil {
			state.Repos = append(state.Repos, brief.Place{Name: name, Path: checkout})
		}
	}
	return state
}
