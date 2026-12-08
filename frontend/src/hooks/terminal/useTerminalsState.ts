'use client'

import { useCallback, useEffect, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import type { ProjectChange } from '@/types/Project'
import { forgetShell } from '@/utils/KnownShells'
import { newPanelShell, panelKindsOf, panelShellOf, parseStoredPanelShells } from '@/utils/PanelShells'
import { withKeyRenamed, withoutKey } from '@/utils/Records'

const PANEL_HEIGHT_KEY = 'brood.terminal.height'
const PANEL_SHELLS_KEY = 'brood.terminal.panels'
const DEFAULT_PANEL_HEIGHT = 260
export const MIN_PANEL_HEIGHT = 120

// Hidden keeps the panel's shell attached behind ⌘J; a project with no entry has no panel, either never opened or its shell exited.
type PanelState = 'open' | 'hidden'

function parseStoredHeight(stored: string | null) {
  const height = Number(stored)
  return height >= MIN_PANEL_HEIGHT ? height : DEFAULT_PANEL_HEIGHT
}

export function useTerminalsState(project: string | null, projectChange: ProjectChange | null, agentIds: string[]) {
  const [panels, setPanels] = useState<Record<string, PanelState>>({})
  // Each project's panel shell, kept across reloads so ⌘J after one reattaches to the same shell.
  const [panelShells, setPanelShells] = usePersistedState<Record<string, string>>(PANEL_SHELLS_KEY, {}, parseStoredPanelShells)
  const [panelHeight, setPanelHeight] = usePersistedState(PANEL_HEIGHT_KEY, DEFAULT_PANEL_HEIGHT, parseStoredHeight)

  useEffect(() => {
    if (projectChange?.kind === 'renamed') {
      setPanels((current) => withKeyRenamed(current, projectChange.from, projectChange.to))
      setPanelShells((current) => withKeyRenamed(current, projectChange.from, projectChange.to))
    }
    if (projectChange?.kind === 'removed') {
      for (const name of projectChange.names) {
        const panel = panelShells[name]
        if (!panel) continue
        for (const kind of panelKindsOf(agentIds)) {
          const shell = panelShellOf(panel, kind)
          forgetShell(shell)
          void broodApi.closeTerminal(shell).catch(() => {})
        }
      }
      setPanels((current) => projectChange.names.reduce(withoutKey, current))
      setPanelShells((current) => projectChange.names.reduce(withoutKey, current))
    }
  }, [projectChange])

  const resizePanel = useCallback((height: number) => {
    setPanelHeight(Math.max(MIN_PANEL_HEIGHT, Math.round(height)))
  }, [])

  const togglePanel = useCallback(() => {
    if (project === null) return
    setPanelShells((current) => (project in current ? current : { ...current, [project]: newPanelShell() }))
    setPanels((current) => ({ ...current, [project]: current[project] === 'open' ? 'hidden' : 'open' }))
  }, [project])

  return {
    project,
    panels,
    panelShells,
    panelOpen: project !== null && panels[project] === 'open',
    panelHeight,
    resizePanel,
    togglePanel,
    hidePanel() {
      if (project !== null) setPanels((current) => ({ ...current, [project]: 'hidden' }))
    },
    panelExited(panelProject: string) {
      setPanels((current) => withoutKey(current, panelProject))
      setPanelShells((current) => withoutKey(current, panelProject))
    },
  }
}
