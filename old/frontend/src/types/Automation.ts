import type { Handoff, RunEvent, RunOutcome } from './Agent'

// The folder under the project's notes that holds its automations.
export const AUTOMATIONS_FOLDER = 'automations'

export type AutomationNodeKind = 'trigger' | 'agent'

// A trigger starts an active automation: every waits a duration as Go writes one, such as 30m, after its last run, and manual fires only when it is run by hand, and a connector's kind, such as github, when its service has something new.
export interface Trigger {
  kind: string
  // A string as the page writes it. A file written by hand can hold anything here, which the automation's problem then names.
  config: unknown
}

// One trigger or step of an automation, naming the nodes it comes after. A step runs a saved agent, and one whose agent is a decision is the one node more than one node may come after. Exactly one of trigger or agent is set.
export interface AutomationNode {
  name: string
  after: string[]
  trigger?: Trigger
  agent?: string
}

// An automation is a markdown file under the project's automations/ folder: a graph of triggers and steps, laid out by the page.
export interface Automation {
  name: string
  active: boolean
  nodes: AutomationNode[]
  notes: string
  // Why the file cannot run as it stands, empty when it can.
  problem?: string
  // What keeps a trigger from firing though the file can run, such as GitHub not being connected, left out when nothing does.
  notice?: string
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
  // The steps after a decision that it said the run goes on to.
  chose?: string[]
  // What a decision handed each step it chose, of what it was handed itself.
  handed?: Record<string, Handoff[]>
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
