// The folder under the project's notes that holds its automations.
export const AUTOMATIONS_FOLDER = 'automations'

export type TriggerKind = 'every' | 'manual'

// A trigger starts an active automation: every waits a duration as Go writes one, such as 30m, after its last run, and manual fires only when it is run by hand.
export interface Trigger {
  kind: TriggerKind
  // A string as the page writes it. A file written by hand can hold anything here, which the automation's problem then names.
  config: unknown
}

// What started a run: a trigger's kind and what about it fired, and for a procedure's step the notes the steps before it handed off.
export interface RunEvent {
  kind: TriggerKind
  subject?: string
  handoffs?: { step: string; note: string }[]
}

// An automation is a markdown file under the project's automations/ folder. Any one of its triggers starts it, and with none it runs only when asked.
export interface Automation {
  name: string
  active: boolean
  agent: string
  // The model the agent starts on, as its --model takes it; without one the agent starts on its own.
  model?: string
  triggers: Trigger[]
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
