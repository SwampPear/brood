// The agents and their default commands are the backend's; the page reads them from GET /api/agents.
export interface AgentInfo {
  id: string
  defaultCommand: string
}
