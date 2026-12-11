'use client'

import { useProcedures } from '@/hooks/procedures/useProcedures'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { inboxItemsOf } from '@/utils/Inbox'

// The agents of the project's procedures that wait on the person, and how one is answered.
export function useInbox(project: string) {
  const workspace = useWorkspace()
  const procedures = useProcedures(project, workspace.proceduresHeard)
  return {
    items: inboxItemsOf(procedures.runs, workspace.terminalStates),
    loaded: procedures.loaded,
    failure: procedures.failure,
    answer: procedures.answer,
  }
}
