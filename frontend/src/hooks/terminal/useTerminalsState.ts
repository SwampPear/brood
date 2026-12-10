'use client'

import { useCallback, useEffect, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { isRootRemovedBy, PROJECT_ROOT, type DocChange, type DocRoot } from '@/types/Doc'
import type { ScopeChange } from '@/types/Project'
import { forgetShell } from '@/utils/KnownShells'
import {
  checkoutsOf,
  newPanelShell,
  panelKindsOf,
  panelShellOf,
  parseStoredPanelShells,
  withCheckout,
  withCheckoutsRenamed,
  withoutCheckouts,
  type ByCheckout,
} from '@/utils/PanelShells'
import { keysWithin, withoutScopes, withScopeKeysRenamed } from '@/utils/Scopes'

const PANEL_HEIGHT_KEY = 'brood.terminal.height'
const PANEL_SHELLS_KEY = 'brood.terminal.panels'
const DEFAULT_PANEL_HEIGHT = 260
export const MIN_PANEL_HEIGHT = 120

// Hidden keeps the panel's shell attached behind ⌘J; a checkout with no entry has no panel, either never opened or its shell exited.
type PanelState = 'open' | 'hidden'

function parseStoredHeight(stored: string | null) {
  const height = Number(stored)
  return height >= MIN_PANEL_HEIGHT ? height : DEFAULT_PANEL_HEIGHT
}

export function useTerminalsState(
  scope: string | null,
  // The checkout a terminal opened now belongs to, and so the one whose panel is on show.
  root: DocRoot,
  // Whether the roots are the open project's, so the root is its own and not a guess from a tree that has yet to arrive.
  rootsAreCurrent: boolean,
  scopeChange: ScopeChange | null,
  docChange: DocChange | null,
  agentIds: string[],
) {
  const [panels, setPanels] = useState<ByCheckout<PanelState>>({})
  // Each checkout's panel shell, kept across reloads so ⌘J after one reattaches to the same shell.
  const [panelShells, setPanelShells] = usePersistedState<ByCheckout<string>>(PANEL_SHELLS_KEY, {}, parseStoredPanelShells)
  const [panelHeight, setPanelHeight] = usePersistedState(PANEL_HEIGHT_KEY, DEFAULT_PANEL_HEIGHT, parseStoredHeight)

  function endShellsOf(panel: string) {
    for (const kind of panelKindsOf(agentIds)) {
      const shell = panelShellOf(panel, kind)
      forgetShell(shell)
      void broodApi.closeTerminal(shell).catch(() => {})
    }
  }

  useEffect(() => {
    if (scopeChange?.kind === 'renamed') {
      setPanels((current) => withScopeKeysRenamed(current, scopeChange.from, scopeChange.to))
      setPanelShells((current) => withScopeKeysRenamed(current, scopeChange.from, scopeChange.to))
    }
    if (scopeChange?.kind === 'removed') {
      for (const closing of keysWithin(panelShells, scopeChange.scopes)) checkoutsOf(panelShells, closing).forEach(([, panel]) => endShellsOf(panel))
      setPanels((current) => withoutScopes(current, scopeChange.scopes))
      setPanelShells((current) => withoutScopes(current, scopeChange.scopes))
    }
  }, [scopeChange])

  function endPanels(panelScope: string, roots: DocRoot[]) {
    if (roots.length === 0) return
    for (const root of roots) {
      const panel = panelShells[panelScope]?.[root]
      if (panel !== undefined) endShellsOf(panel)
    }
    setPanels((current) => withoutCheckouts(current, panelScope, roots))
    setPanelShells((current) => withoutCheckouts(current, panelScope, roots))
  }

  // A panel goes only with its whole checkout, as a terminal's tab does.
  useEffect(() => {
    if (docChange === null) return
    const changed = docChange.scope
    if (docChange.kind === 'repo-renamed') {
      setPanels((current) => withCheckoutsRenamed(current, changed, docChange.from, docChange.to))
      setPanelShells((current) => withCheckoutsRenamed(current, changed, docChange.from, docChange.to))
      return
    }
    endPanels(
      changed,
      checkoutsOf(panelShells, changed)
        .map(([checkout]) => checkout)
        .filter((checkout) => isRootRemovedBy(docChange, checkout)),
    )
  }, [docChange])

  // A project that has a checkout never shows the panel of its own folder, from before it had one or from before panels had a checkout, so that panel's shells are ended rather than left running out of reach.
  useEffect(() => {
    if (scope !== null && rootsAreCurrent && root !== PROJECT_ROOT && panelShells[scope]?.[PROJECT_ROOT] !== undefined)
      endPanels(scope, [PROJECT_ROOT])
  }, [scope, root, rootsAreCurrent, panelShells])

  const resizePanel = useCallback((height: number) => {
    setPanelHeight(Math.max(MIN_PANEL_HEIGHT, Math.round(height)))
  }, [])

  const togglePanel = useCallback(() => {
    if (scope === null || !rootsAreCurrent) return
    setPanelShells((current) => (current[scope]?.[root] === undefined ? withCheckout(current, scope, root, newPanelShell()) : current))
    setPanels((current) => withCheckout(current, scope, root, current[scope]?.[root] === 'open' ? 'hidden' : 'open'))
  }, [scope, root, rootsAreCurrent])

  return {
    scope,
    root,
    panels,
    panelShells,
    panelOpen: scope !== null && panels[scope]?.[root] === 'open',
    panelHeight,
    resizePanel,
    togglePanel,
    hidePanel() {
      if (scope !== null) setPanels((current) => withCheckout(current, scope, root, 'hidden'))
    },
    panelExited(panelScope: string, panelRoot: DocRoot) {
      setPanels((current) => withoutCheckouts(current, panelScope, [panelRoot]))
      setPanelShells((current) => withoutCheckouts(current, panelScope, [panelRoot]))
    },
  }
}
