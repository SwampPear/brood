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

// shellEnv is what a new shell is born with: the brief in each form an agent takes it, and where brood's MCP tools are. A shell running an agent's default line gets the brief that names the tools, since that line connects them; a plain shell or a line the profile wrote gets the one that names the routes.
// shellEnv is what a new shell is handed. Its tools are addressed to the profile and project it opened in, so a profile opened since never moves them.
func shellEnv(workspace *app.Workspace, apiURL, mcpToken, profile, project, projectDir, cwd, agentID, agentCommand string) map[string]string {
	surface := brief.Terminal
	if agent, known := config.AgentByID(agentID); known && agentCommand == agent.DefaultCommand {
		surface = brief.Agent
	}
	said := brief.Write(briefState(workspace, surface, apiURL, profile, project, projectDir, cwd))
	mcpURL := apiURL + "/mcp/" + mcpToken + "/" + url.PathEscape(profile) + "/" + url.PathEscape(project)
	mcpConfig, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{"brood": map[string]string{"type": "http", "url": mcpURL}}})
	return map[string]string{
		"BROOD_BRIEF":      said,
		"BROOD_BRIEF_TOML": brief.TOMLString(said),
		"BROOD_BRIEF_MUSE": said + "\n\n" + brief.MuseClosing,
		"BROOD_MCP_URL":    mcpURL,
		"BROOD_MCP_CONFIG": string(mcpConfig),
	}
}

func briefState(workspace *app.Workspace, surface brief.Surface, apiURL, profile, project, dir, cwd string) brief.State {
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
	state.Profile = profile
	repos, _ := home.Repos(dir)
	for _, name := range repos {
		if checkout, err := workspace.RootDirIn(profile, project, app.RepoRoot(name)); err == nil {
			state.Repos = append(state.Repos, brief.Place{Name: name, Path: checkout})
		}
	}
	return state
}
