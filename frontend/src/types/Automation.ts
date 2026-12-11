// The folder under the project's notes that holds its automations.
export const AUTOMATIONS_FOLDER = 'automations'

// What started a run: manual, a procedure's trigger's kind and what about it fired, or procedure for a procedure's step, with the notes the steps before it handed off.
export interface RunEvent {
  kind: string
  subject?: string
  handoffs?: { step: string; note: string }[]
}

// An automation is a markdown file under the project's automations/ folder, run by hand or as a procedure's step.
export interface Automation {
  name: string
  agent: string
  // The model the agent starts on, as its --model takes it; without one the agent starts on its own.
  model?: string
  instructions: string
  // Why the file cannot run as it stands, empty when it can.
  problem?: string
}

export type RunOutcome = 'running' | 'ended' | 'timed out' | 'failed' | 'interrupted'

export interface AutomationRun {
  automation: string
  session: string
  event: RunEvent
  agent: string
  model?: string
  startedAt: string
  endedAt: string | null
  outcome: RunOutcome
  error?: string
  // What the agent handed off as it ended the run.
  note?: string
}

export interface AutomationList {
  automations: Automation[]
  runs: AutomationRun[]
}
