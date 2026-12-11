// The agents and their default commands are the backend's; the page reads them from GET /api/terminal-agents.
export interface TerminalAgentInfo {
  id: string
  defaultCommand: string
  // The models an agent is offered for this terminal agent, each as its --model takes it.
  models: string[]
}
