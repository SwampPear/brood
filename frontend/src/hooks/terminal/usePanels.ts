'use client'

import { createContext, useContext } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { PanelKind } from '@/types/Panel'
import {
  parseStoredPanels,
  withKindPicked,
  withCheckoutPanelDropped,
  withPanelShellGone,
  withPanelMoved,
  withPanelToggled,
} from '@/utils/terminal/Panels'
import { newSession } from '@/utils/terminal/Shells'

// The bottom terminal of each checkout, kept in the page as its tabs are.
export function usePanelsState() {
  const { project, checkout } = useTabs()
  const [panels, setPanels] = usePersistedState('brood.panels', {}, parseStoredPanels)

  return {
    project,
    panel: project === null || checkout === null ? null : (panels[project]?.[checkout] ?? null),
    toggle() {
      if (project !== null && checkout !== null) setPanels((current) => withPanelToggled(current, project, checkout, newSession))
    },
    pick(kind: PanelKind) {
      if (project !== null && checkout !== null) setPanels((current) => withKindPicked(current, project, checkout, kind, newSession))
    },
    shellGone(from: string, root: string, session: string) {
      setPanels((current) => withPanelShellGone(current, from, root, session))
    },
    checkoutDeleted(root: string) {
      if (project !== null) setPanels((current) => withCheckoutPanelDropped(current, project, root))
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
