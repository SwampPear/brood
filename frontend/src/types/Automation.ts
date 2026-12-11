import type { RunEvent, RunOutcome } from './Agent'

// The folder under the project's notes that holds its automations.
export const AUTOMATIONS_FOLDER = 'automations'

export type AutomationNodeKind = 'trigger' | 'agent'

export type TriggerKind = 'every' | 'manual'

// A trigger starts an active automation: every waits a duration as Go writes one, such as 30m, after its last run, and manual fires only when it is run by hand.
export interface Trigger {
  kind: TriggerKind
  // A string as the page writes it. A file written by hand can hold anything here, which the automation's problem then names.
  config: unknown
}

// One trigger or step of an automation, naming the nodes it comes after. A step runs a saved agent. Exactly one of trigger or agent is set.
export interface AutomationNode {
  name: string
  after: string[]
  trigger?: Trigger
  agent?: string
  // A step whose agent chooses which of the steps after it continue.
  choose?: boolean
}

// An automation is a markdown file under the project's automations/ folder: a graph of triggers and steps, laid out by the page.
export interface Automation {
  name: string
  active: boolean
  nodes: AutomationNode[]
  notes: string
  // Why the file cannot run as it stands, empty when it can.
  problem?: string
}

export type StepOutcome = RunOutcome | 'pending' | 'skipped' | 'not chosen'

export interface StepRun {
  node: string
  session?: string
  startedAt: string | null
  endedAt: string | null
  outcome: StepOutcome
  error?: string
  // What the step's agent handed off as it ended, which the steps after it are told.
  note?: string
  // What the step's agent last asked the person, and what they said. A question with no answer holds the step until one comes.
  question?: string
  answer?: string
  // The steps after it that a choosing step's agent said continue.
  chose?: string[]
}

export interface AutomationRun {
  automation: string
  id: string
  event: RunEvent
  startedAt: string
  endedAt: string | null
  outcome: RunOutcome
  steps: StepRun[]
}

export interface AutomationList {
  automations: Automation[]
  runs: AutomationRun[]
}

export const nodeKindOf = (node: AutomationNode): AutomationNodeKind | null => (node.trigger ? 'trigger' : node.agent !== undefined ? 'agent' : null)
