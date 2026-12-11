// The folder under the project's notes that holds its agents.
export const AGENTS_FOLDER = 'agents'

export interface Handoff {
  step: string
  note: string
}

// What started a run: manual, an automation's trigger's kind and what about it fired, or automation for an automation's step, with the notes the steps before it handed off.
export interface RunEvent {
  kind: string
  subject?: string
  handoffs?: Handoff[]
}

// An agent is a markdown file under the project's agents/ folder, run by hand or as an automation's step.
export interface Agent {
  name: string
  terminalAgent: string
  // The model the agent starts on, as its --model takes it; without one the agent starts on its own.
  model?: string
  instructions: string
  // Why the file cannot run as it stands, empty when it can.
  problem?: string
}

export type RunOutcome = 'running' | 'ended' | 'timed out' | 'failed' | 'interrupted'

export interface AgentRun {
  agent: string
  session: string
  event: RunEvent
  terminalAgent: string
  model?: string
  startedAt: string
  endedAt: string | null
  outcome: RunOutcome
  error?: string
  // What the agent handed off as it ended the run.
  note?: string
}

export interface AgentList {
  agents: Agent[]
  runs: AgentRun[]
}
