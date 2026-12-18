import type { RunOutcome } from './Agent'

export type Trigger =
  | { kind: 'manual' }
  | { kind: 'input' } // Started as a step of another automation, with what that step was handed.
  | { kind: 'every'; every: string } // A duration as Go writes one, such as 1h30m.
  | { kind: 'github'; on: string; repo: string }

// A trigger, a step that runs an agent or another automation, or the output. One that is none of these is written wrong, and the automation's problem says so.
export interface AutomationNode {
  name: string
  after: string[] // The nodes it waits for.
  trigger: Trigger | null
  agent: string | null
  automation: string | null // Run from its input, as a step.
  output: boolean // Where what is handed back to an automation that runs this one comes out.
}

export interface Automation {
  name: string
  active: boolean // Whether its triggers start it.
  problem: string | null // Why its file cannot run as it stands.
  notice: string | null // Why nothing on GitHub starts it, though it can be run.
  runsAsStep: boolean // Whether it has an input and an output, so another automation can run it as a step.
  steps: AutomationStep[] // In the file's order.
  schedule: Schedule | null // None while it runs, or when no schedule starts it.
}

// A node that runs an agent or an automation.
export interface AutomationStep {
  name: string
  runs: string // The agent or the automation, by name.
}

// When its schedules start it next, as the daemon will, and how long after each start the next one comes.
export interface Schedule {
  nextDueAt: number // Milliseconds since 1970.
  everyMs: number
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
