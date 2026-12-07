'use client'

import { useCallback, useEffect, useState } from 'react'

const PANEL_HEIGHT_KEY = 'brood.terminal.height'
const DEFAULT_PANEL_HEIGHT = 260
export const MIN_PANEL_HEIGHT = 120

// Hidden keeps the panel's shell attached behind ⌘J; a project with no entry has no panel, either never opened or its shell exited.
type PanelState = 'open' | 'hidden'

export function useTerminalsState(project: string | null) {
  const [panels, setPanels] = useState<Record<string, PanelState>>({})
  const [panelHeight, setPanelHeight] = useState(DEFAULT_PANEL_HEIGHT)

  useEffect(() => {
    const storedHeight = Number(localStorage.getItem(PANEL_HEIGHT_KEY))
    if (storedHeight >= MIN_PANEL_HEIGHT) setPanelHeight(storedHeight)
  }, [])

  const resizePanel = useCallback((height: number) => {
    const next = Math.max(MIN_PANEL_HEIGHT, Math.round(height))
    setPanelHeight(next)
    localStorage.setItem(PANEL_HEIGHT_KEY, String(next))
  }, [])

  const togglePanel = useCallback(() => {
    if (project === null) return
    setPanels((current) => ({ ...current, [project]: current[project] === 'open' ? 'hidden' : 'open' }))
  }, [project])

  return {
    project,
    panels,
    panelOpen: project !== null && panels[project] === 'open',
    panelHeight,
    resizePanel,
    togglePanel,
    hidePanel() {
      if (project !== null) setPanels((current) => ({ ...current, [project]: 'hidden' }))
    },
    panelExited(panelProject: string) {
      setPanels(({ [panelProject]: _exited, ...rest }) => rest)
    },
  }
}
