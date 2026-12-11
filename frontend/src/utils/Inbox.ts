import type { AutomationRun, StepRun } from '@/types/Automation'
import type { TerminalState } from '@/types/Terminal'
import { stateOf } from './TerminalStates'

// One agent of an automation's run that has stopped for the person: it asked them a question, or its terminal calls for them with none asked.
export interface InboxItem {
  automation: string
  node: string
  session: string
  question: string | null
}

export const hasOpenQuestion = (step: StepRun) => Boolean(step.question) && !step.answer

// The steps going that wait on the person, those that asked before those that only stopped, each in the order its run lists it.
export function inboxItemsOf(runs: AutomationRun[], states: Record<string, TerminalState>): InboxItem[] {
  const items = runs
    .filter((run) => run.outcome === 'running')
    .flatMap((run) =>
      run.steps.flatMap((step): InboxItem[] => {
        if (step.outcome !== 'running' || !step.session) return []
        if (hasOpenQuestion(step)) return [{ automation: run.automation, node: step.node, session: step.session, question: step.question! }]
        if (stateOf(states, step.session) !== 'waiting') return []
        return [{ automation: run.automation, node: step.node, session: step.session, question: null }]
      }),
    )
  return [...items.filter((item) => item.question !== null), ...items.filter((item) => item.question === null)]
}
