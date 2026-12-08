'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import type { ProjectChange } from '@/types/Project'
import { forgetShell } from '@/utils/KnownShells'
import { newPanelShell, panelKindsOf, panelShellOf, parseStoredPanelShells } from '@/utils/PanelShells'

const PANEL_HEIGHT_KEY = 'brood.terminal.height'
const PANEL_SHELLS_KEY = 'brood.terminal.panels'
const DEFAULT_PANEL_HEIGHT = 260
export const MIN_PANEL_HEIGHT = 120

// Hidden keeps the panel's shell attached behind ⌘J; a project with no entry has no panel, either never opened or its shell exited.
type PanelState = 'open' | 'hidden'

const without = <Value>(record: Record<string, Value>, key: string) => {
  const { [key]: _dropped, ...rest } = record
  return rest
}

const renamed = <Value>(record: Record<string, Value>, from: string, to: string) =>
  from in record ? { ...without(record, from), [to]: record[from] } : record

export function useTerminalsState(project: string | null, projectChange: ProjectChange | null, agentIds: string[]) {
  const [panels, setPanels] = useState<Record<string, PanelState>>({})
  // Each project's panel shell, kept across reloads so ⌘J after one reattaches to the same shell.
  const [panelShells, setPanelShells] = useState<Record<string, string>>({})
  const [panelHeight, setPanelHeight] = useState(DEFAULT_PANEL_HEIGHT)
  // The first render has no localStorage to read, and writing before reading would empty what is about to be restored.
  const hydrated = useRef(false)

  useEffect(() => {
    const storedHeight = Number(localStorage.getItem(PANEL_HEIGHT_KEY))
    if (storedHeight >= MIN_PANEL_HEIGHT) setPanelHeight(storedHeight)
    setPanelShells(parseStoredPanelShells(localStorage.getItem(PANEL_SHELLS_KEY)))
    hydrated.current = true
  }, [])

  useEffect(() => {
    if (hydrated.current) localStorage.setItem(PANEL_SHELLS_KEY, JSON.stringify(panelShells))
  }, [panelShells])

  useEffect(() => {
    if (projectChange?.kind === 'renamed') {
      setPanels((current) => renamed(current, projectChange.from, projectChange.to))
      setPanelShells((current) => renamed(current, projectChange.from, projectChange.to))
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
      setPanels((current) => projectChange.names.reduce(without, current))
      setPanelShells((current) => projectChange.names.reduce(without, current))
    }
  }, [projectChange])

  const resizePanel = useCallback((height: number) => {
    const next = Math.max(MIN_PANEL_HEIGHT, Math.round(height))
    setPanelHeight(next)
    localStorage.setItem(PANEL_HEIGHT_KEY, String(next))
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
      setPanels((current) => without(current, panelProject))
      setPanelShells((current) => without(current, panelProject))
    },
  }
}
