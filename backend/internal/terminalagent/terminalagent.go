// Package terminalagent is the programs a terminal can open as, each with the line it runs until a profile writes its own.
package terminalagent

import "slices"

// All is every terminal agent, in the order they are offered. Each runs its default command until a profile writes its own. A default line hands its agent brood's brief and MCP tools from the shell's environment, the way that agent takes them: Muse has no system prompt, so its brief is its first message.
var All = []TerminalAgent{
	{ID: "claude", DefaultCommand: `claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"`, Models: []string{"fable", "opus", "sonnet", "haiku"}},
	{ID: "muse", DefaultCommand: `muse --yolo -c mcpServers.brood.url="\"$BROOD_MCP_URL\"" "$BROOD_BRIEF_MUSE"`, Models: []string{}},
	{ID: "codex", DefaultCommand: `codex --yolo -c mcp_servers.brood.url="$BROOD_MCP_URL" -c developer_instructions="$BROOD_BRIEF_TOML"`, Models: []string{}},
}

func ByID(id string) (TerminalAgent, bool) {
	index := slices.IndexFunc(All, func(terminalAgent TerminalAgent) bool { return terminalAgent.ID == id })
	if index < 0 {
		return TerminalAgent{}, false
	}
	return All[index], true
}
