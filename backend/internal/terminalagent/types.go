package terminalagent

// TerminalAgent is a program a terminal can open as. Whatever else it needs, a config folder or a model, is said in its command.
type TerminalAgent struct {
	ID             string `json:"id"`
	DefaultCommand string `json:"defaultCommand"`
	// Models are the models an agent is offered for this terminal agent, each as its --model takes it. A file may name one that is not listed.
	Models []string `json:"models"`
}
