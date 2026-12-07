package config

// Agents are the programs a terminal can open as, in the order they are offered. Each is a login shell with a line typed into it once it is up.
var Agents = []string{"claude", "muse", "codex"}

// DefaultCommands is what each agent runs until a profile writes its own line. Whatever else an agent needs, a config folder or a model, is said in the line itself.
var DefaultCommands = map[string]string{
	"claude": "claude --dangerously-skip-permissions",
	"muse":   "muse --yolo",
	"codex":  "codex --yolo",
}
