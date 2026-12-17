import type { RunOutcome } from './Agent'

export type Trigger =
  | { kind: 'manual' }
  | { kind: 'every'; every: string } // A duration as Go writes one, such as 1h30m.
  | { kind: 'github'; on: string; repo: string }

// A trigger, or a step that runs an agent. One with neither is written wrong, and the automation's problem says so.
export interface AutomationNode {
  name: string
  after: string[] // The nodes it waits for.
  trigger: Trigger | null
  agent: string | null
}

export interface Automation {
  name: string
  active: boolean // Whether its triggers start it.
  problem: string | null // Why its file cannot run as it stands.
  notice: string | null // Why nothing on GitHub starts it, though it can be run.
}

export type StepOutcome = RunOutcome | 'pending' | 'skipped' | 'not chosen'

export interface Handoff {
  step: string // That handed it off.
  note: string
}

export interface Chosen {
  step: string
  handed: Handoff[]
}

export interface StepRun {
  node: string
  session: string | null // Its agent's shell, once that has started.
  startedAt: number | null // Milliseconds since 1970, as is `endedAt`.
  endedAt: number | null
  outcome: StepOutcome
  error: string | null
  note: string | null // What it handed to the steps after it.
  chose?: Chosen[] | null // The steps a decision went on to; null for any other step, and absent from a run logged before there were decisions.
}

export interface AutomationRun {
  automation: string
  id: string
  startedAt: number
  endedAt: number | null
  outcome: RunOutcome
  startedBy: string | null // What was opened on GitHub; null for a run by hand or by a schedule.
  steps: StepRun[]
}

export interface Automations {
  automations: Automation[]
  runs: AutomationRun[] // Newest first.
}
