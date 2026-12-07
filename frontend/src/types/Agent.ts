export const AGENT_IDS = ['claude', 'muse', 'codex'] as const

export type AgentId = (typeof AGENT_IDS)[number]

export interface AgentInfo {
  id: AgentId
  // What the agent runs until a profile writes a line of its own.
  defaultCommand: string
}
