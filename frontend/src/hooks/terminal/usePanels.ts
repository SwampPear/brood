'use client'

import { createContext, useContext } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { useProjects } from '@/hooks/explorer/useProjects'
import { useTree } from '@/hooks/explorer/useTree'
import type { PanelKind } from '@/types/Panel'
import { terminalRootOf } from '@/utils/tabs/Tabs'
import { parseStoredPanels, withKindPicked, withPanelMoved, withPanelShellGone, withPanelToggled } from '@/utils/terminal/Panels'
import { newSession } from '@/utils/terminal/Shells'

// The bottom terminal of each project, kept in the page as its tabs are.
export function usePanelsState() {
  const { open: project } = useProjects()
  const tree = useTree()
  const [panels, setPanels] = usePersistedState('brood.panels', {}, parseStoredPanels)

  return {
    project,
    panel: project === null ? null : (panels[project] ?? null),
    toggle() {
      if (project !== null) setPanels((current) => withPanelToggled(current, project, terminalRootOf(tree.roots), newSession))
    },
    pick(kind: PanelKind) {
      if (project !== null) setPanels((current) => withKindPicked(current, project, kind, newSession))
    },
    shellGone(from: string, session: string) {
      setPanels((current) => withPanelShellGone(current, from, session))
    },
    // The project at `from` was renamed to `to`, or deleted when `to` is null.
    projectMoved(from: string, to: string | null) {
      setPanels((current) => withPanelMoved(current, from, to))
    },
  }
}

export type PanelsState = ReturnType<typeof usePanelsState>

export const PanelsContext = createContext<PanelsState | null>(null)

export function usePanels(): PanelsState {
  const panels = useContext(PanelsContext)
  if (!panels) throw new Error('usePanels needs a PanelsProvider above it')
  return panels
}
