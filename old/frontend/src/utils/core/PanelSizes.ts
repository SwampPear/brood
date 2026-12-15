export interface PanelSize {
  storageKey: string
  initial: number
  min: number
  max: number
}

export const SIDEBAR_WIDTH: PanelSize = { storageKey: 'brood.sidebar.width', initial: 240, min: 180, max: 480 }
export const TERMINAL_HEIGHT: PanelSize = { storageKey: 'brood.terminal.height', initial: 260, min: 120, max: Infinity }

// What the main content keeps beside the sidebar (about 60 characters of prose) and above the terminal (the top bar and about 8 lines of editor), so neither panel crowds it out.
export const MAIN_MIN_WIDTH = 480
export const MAIN_MIN_HEIGHT = 200

// The least a pane of a split terminal is given, about 20 columns by 5 lines.
export const PANE_MIN_WIDTH = 160
export const PANE_MIN_HEIGHT = 80

// The minimum wins when a small window leaves the maximum below it.
export const clampPanelSize = (size: number, min: number, max: number) => Math.round(Math.max(min, Math.min(size, max)))

export function parseStoredPanelSize(stored: string | null, panel: PanelSize) {
  const size = Number(stored)
  return size >= panel.min ? size : panel.initial
}

// Before the container is measured there is nothing to leave room for, so only the panel's own maximum applies.
export const panelMaxWithin = (panel: PanelSize, containerSize: number | null, mainMin: number) =>
  containerSize === null ? panel.max : Math.min(panel.max, containerSize - mainMin)
