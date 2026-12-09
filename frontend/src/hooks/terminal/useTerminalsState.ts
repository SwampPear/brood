'use client'

import { useCallback, useEffect, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import type { ScopeChange } from '@/types/Project'
import { forgetShell } from '@/utils/KnownShells'
import { newPanelShell, panelKindsOf, panelShellOf, parseStoredPanelShells } from '@/utils/PanelShells'
import { withoutKey } from '@/utils/Records'
import { keysWithin, onlyWithin, withoutScopes, withScopeKeysRenamed } from '@/utils/Scopes'

const PANEL_HEIGHT_KEY = 'brood.terminal.height'
const PANEL_SHELLS_KEY = 'brood.terminal.panels'
const DEFAULT_PANEL_HEIGHT = 260
export const MIN_PANEL_HEIGHT = 120

// Hidden keeps the panel's shell attached behind ⌘J; a scope with no entry has no panel, either never opened or its shell exited.
type PanelState = 'open' | 'hidden'

function parseStoredHeight(stored: string | null) {
  const height = Number(stored)
  return height >= MIN_PANEL_HEIGHT ? height : DEFAULT_PANEL_HEIGHT
}

export function useTerminalsState(profile: string | null, scope: string | null, scopeChange: ScopeChange | null, agentIds: string[]) {
  const [panels, setPanels] = useState<Record<string, PanelState>>({})
  // Each project's panel shell, kept across reloads so ⌘J after one reattaches to the same shell.
  const [panelShells, setPanelShells] = usePersistedState<Record<string, string>>(PANEL_SHELLS_KEY, {}, parseStoredPanelShells)
  const [panelHeight, setPanelHeight] = usePersistedState(PANEL_HEIGHT_KEY, DEFAULT_PANEL_HEIGHT, parseStoredHeight)

  useEffect(() => {
    if (scopeChange?.kind === 'renamed') {
      setPanels((current) => withScopeKeysRenamed(current, scopeChange.from, scopeChange.to))
      setPanelShells((current) => withScopeKeysRenamed(current, scopeChange.from, scopeChange.to))
    }
    if (scopeChange?.kind === 'removed') {
      for (const closing of keysWithin(panelShells, scopeChange.scopes)) {
        const panel = panelShells[closing]!
        for (const kind of panelKindsOf(agentIds)) {
          const shell = panelShellOf(panel, kind)
          forgetShell(shell)
          void broodApi.closeTerminal(shell).catch(() => {})
        }
      }
      setPanels((current) => withoutScopes(current, scopeChange.scopes))
      setPanelShells((current) => withoutScopes(current, scopeChange.scopes))
    }
  }, [scopeChange])

  const resizePanel = useCallback((height: number) => {
    setPanelHeight(Math.max(MIN_PANEL_HEIGHT, Math.round(height)))
  }, [])

  const togglePanel = useCallback(() => {
    if (scope === null) return
    setPanelShells((current) => (scope in current ? current : { ...current, [scope]: newPanelShell() }))
    setPanels((current) => ({ ...current, [scope]: current[scope] === 'open' ? 'hidden' : 'open' }))
  }, [scope])

  return {
    scope,
    panels: onlyWithin(panels, profile),
    panelShells,
    panelOpen: scope !== null && panels[scope] === 'open',
    panelHeight,
    resizePanel,
    togglePanel,
    hidePanel() {
      if (scope !== null) setPanels((current) => ({ ...current, [scope]: 'hidden' }))
    },
    panelExited(panelScope: string) {
      setPanels((current) => withoutKey(current, panelScope))
      setPanelShells((current) => withoutKey(current, panelScope))
    },
  }
}
