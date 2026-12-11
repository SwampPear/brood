'use client'

import { useAutomations } from '@/hooks/automations/useAutomations'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { inboxItemsOf } from '@/utils/inbox/Inbox'

// The agents of the project's automations that wait on the person, and how one is answered.
export function useInbox(project: string) {
  const workspace = useWorkspace()
  const automations = useAutomations(project, workspace.automationsHeard)
  return {
    items: inboxItemsOf(automations.runs, workspace.terminalStates),
    loaded: automations.loaded,
    failure: automations.failure,
    answer: automations.answer,
  }
}
