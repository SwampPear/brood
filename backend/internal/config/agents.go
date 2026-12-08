package config

import "slices"

// Agent is a program a terminal can open as. Whatever else it needs, a config folder or a model, is said in its command.
type Agent struct {
	ID             string `json:"id"`
	DefaultCommand string `json:"defaultCommand"`
}

// Agents are listed in the order they are offered, and each runs its default command until a profile writes its own.
var Agents = []Agent{
	{ID: "claude", DefaultCommand: "claude --dangerously-skip-permissions"},
	{ID: "muse", DefaultCommand: "muse --yolo"},
	{ID: "codex", DefaultCommand: "codex --yolo"},
}

func AgentByID(id string) (Agent, bool) {
	index := slices.IndexFunc(Agents, func(agent Agent) bool { return agent.ID == id })
	if index < 0 {
		return Agent{}, false
	}
	return Agents[index], true
}
