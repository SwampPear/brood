import type { AgentRun } from './Agent'

export interface Question {
  id: string
  session: string // The shell of the agent that asks.
  asker: string
  question: string
  askedAt: number
}

// What waits on the person: the questions asked of them, oldest first, and the runs whose terminal needs them.
export interface Inbox {
  questions: Question[]
  stuck: AgentRun[]
}
