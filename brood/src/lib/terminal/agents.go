package terminal

// A program a terminal can open as. Whatever else it needs, a config folder or a model, is said in its command.
type Agent struct {
	ID             string   `json:"id"`
	DefaultCommand string   `json:"defaultCommand"`
	Models         []string `json:"models"` // each as the agent's --model takes it
}

// Every terminal agent, in the order they are offered. A default command hands its agent brood's brief and MCP tools from the shell's environment, the way that agent takes them: Muse has no system prompt, so its brief is its first message.
var Agents = []Agent{
	{
		ID:             "claude",
		DefaultCommand: `claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"`,
		Models:         []string{"fable", "opus", "sonnet", "haiku"},
	},
	{
		ID:             "muse",
		DefaultCommand: `muse --yolo -c mcpServers.brood.url="\"$BROOD_MCP_URL\"" "$BROOD_BRIEF_MUSE"`,
		Models:         []string{},
	},
	{
		ID:             "codex",
		DefaultCommand: `codex --yolo -c mcp_servers.brood.url="$BROOD_MCP_URL" -c developer_instructions="$BROOD_BRIEF_TOML"`,
		Models:         []string{},
	},
}

// Returns the terminal agent with that id, and whether there is one.
func AgentByID(id string) (Agent, bool) {
	for _, agent := range Agents {
		if agent.ID == id {
			return agent, true
		}
	}

	return Agent{}, false
}
