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
	// unattended is an automation's run, which nobody watches.
	unattended bool
}

// shellEnv is what a new shell is born with: the brief in each form an agent takes it, where brood's MCP tools are, and where the routes to the other agents are. An agent on its default line gets the brief that names the tools, since that line connects them; a plain shell or a line the profile wrote gets the one that names the routes. Mother's shell alone is handed the passphrase.
func shellEnv(workspace *app.Workspace, place shellPlace, surface brief.Surface, part brief.Part, motherPassphrase string) map[string]string {
	state := briefState(workspace, surface, place.apiURL, place.project, place.projectDir, place.cwd)
	state.Part = part
	state.Unattended = place.unattended
	said := brief.Write(state)
	mcpURL := place.apiURL + "/mcp/" + place.token + "/" + url.PathEscape(place.project)
	mcpConfig, _ := json.Marshal(map[string]any{"mcpServers": map[string]any{"brood": map[string]string{"type": "http", "url": mcpURL}}})
	env := map[string]string{
		"BROOD_BRIEF":      said,
		"BROOD_BRIEF_TOML": brief.TOMLString(said),
		"BROOD_BRIEF_MUSE": said + "\n\n" + brief.MuseClosing,
		"BROOD_MCP_URL":    mcpURL,
		"BROOD_MCP_CONFIG": string(mcpConfig),
		"BROOD_A2A_URL":    place.apiURL + "/a2a/" + place.token + "/" + url.PathEscape(place.project),
	}
	if part == brief.Mother {
		env["BROOD_MOTHER_PASSPHRASE"] = motherPassphrase
	}
	return env
}

// partOf is the part a new shell plays among the agents: any agent is a worker, whatever line it runs, and mother only on its default line, which connects the tools mother's work needs.
func partOf(terminalAgentID, terminalAgentCommand string, mother bool) brief.Part {
	terminalAgent, known := config.TerminalAgentByID(terminalAgentID)
	switch {
	case !known:
		return brief.Alone
	case !mother:
		return brief.Worker
	case terminalAgentCommand == terminalAgent.DefaultCommand:
		return brief.Mother
	}
	return brief.Alone
}

// surfaceOf is how a new shell reaches brood: by the MCP tools when it runs an agent's default line, which connects them, and by the routes otherwise.
func surfaceOf(terminalAgentID, terminalAgentCommand string) brief.Surface {
	if terminalAgent, known := config.TerminalAgentByID(terminalAgentID); known && terminalAgentCommand == terminalAgent.DefaultCommand {
		return brief.TerminalAgent
	}
	return brief.Terminal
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
