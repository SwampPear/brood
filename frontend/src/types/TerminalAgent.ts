// The agents and their default commands are the backend's; the page reads them from GET /api/agents.
export interface TerminalAgentInfo {
  id: string
  defaultCommand: string
  // The models an automation is offered for this agent, each as the agent's --model takes it.
  models: string[]
}
