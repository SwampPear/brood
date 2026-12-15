export interface Agent {
  name: string
  terminalAgent: string
  model: string | null
  problem: string | null // Why its file cannot run as it stands.
}

export type RunOutcome = 'running' | 'ended' | 'failed' | 'timed out' | 'interrupted'

export interface AgentRun {
  agent: string
  session: string // Its shell's.
  terminalAgent: string
  model: string | null
  startedAt: number // Milliseconds since 1970, as is `endedAt`.
  endedAt: number | null
  outcome: RunOutcome
  error: string | null
  note: string | null // What the agent handed off as it ended the run.
}

export interface Agents {
  agents: Agent[]
  runs: AgentRun[] // Newest first.
}
