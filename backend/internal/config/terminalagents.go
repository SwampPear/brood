package config

import "slices"

// TerminalAgent is a program a terminal can open as. Whatever else it needs, a config folder or a model, is said in its command.
type TerminalAgent struct {
	ID             string `json:"id"`
	DefaultCommand string `json:"defaultCommand"`
	// Models are the models an automation is offered for this agent, each as the agent's --model takes it. A file may name one that is not listed.
	Models []string `json:"models"`
}

// TerminalAgents are listed in the order they are offered, and each runs its default command until a profile writes its own. A default line hands its agent brood's brief and MCP tools from the shell's environment, the way that agent takes them: Muse has no system prompt, so its brief is its first message.
var TerminalAgents = []TerminalAgent{
	{ID: "claude", DefaultCommand: `claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"`, Models: []string{"fable", "opus", "sonnet", "haiku"}},
	{ID: "muse", DefaultCommand: `muse --yolo -c mcpServers.brood.url="\"$BROOD_MCP_URL\"" "$BROOD_BRIEF_MUSE"`, Models: []string{}},
	{ID: "codex", DefaultCommand: `codex --yolo -c mcp_servers.brood.url="$BROOD_MCP_URL" -c developer_instructions="$BROOD_BRIEF_TOML"`, Models: []string{}},
}

func TerminalAgentByID(id string) (TerminalAgent, bool) {
	index := slices.IndexFunc(TerminalAgents, func(terminalAgent TerminalAgent) bool { return terminalAgent.ID == id })
	if index < 0 {
		return TerminalAgent{}, false
	}
	return TerminalAgents[index], true
}
