// The folder under the project's notes that holds its automations.
export const AUTOMATIONS_FOLDER = 'automations'

// An automation is a markdown file under the project's automations/ folder. Every is a duration as Go writes one, such as 30m or 24h, and empty for one that runs only when asked.
export interface Automation {
  name: string
  active: boolean
  agent: string
  every: string
  instructions: string
  // Why the file cannot run as it stands, empty when it can.
  problem?: string
}

export type RunOutcome = 'running' | 'ended' | 'timed out' | 'failed' | 'interrupted'

export interface AutomationRun {
  automation: string
  session: string
  trigger: 'manual' | 'schedule'
  agent: string
  startedAt: string
  endedAt: string | null
  outcome: RunOutcome
  error?: string
}

export interface AutomationList {
  automations: Automation[]
  runs: AutomationRun[]
}
