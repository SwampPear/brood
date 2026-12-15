import type { PaneLayout, SplitDirection, TerminalTab } from '@/types/Tab'
import { isRecord } from '@/utils/core/Records'

// Parts of the whole tab, from 0 to 1.
export interface PaneRect {
  left: number
  top: number
  width: number
  height: number
}

export interface PlacedPane {
  session: string
  rect: PaneRect
}

// A split is named by the way to it from the top: '1' for each first side taken, '2' for each second.
export interface PlacedSplit {
  path: string
  direction: SplitDirection
  first: PaneRect
  second: PaneRect
}

const WHOLE: PaneRect = { left: 0, top: 0, width: 1, height: 1 }

// A tab never split has one pane, whose shell has the tab's own id.
export const layoutOf = (tab: TerminalTab): PaneLayout => tab.layout ?? tab.id

export const sessionsOf = (layout: PaneLayout): string[] =>
  typeof layout === 'string' ? [layout] : [...sessionsOf(layout.first), ...sessionsOf(layout.second)]

export function withPaneSplit(layout: PaneLayout, session: string, direction: SplitDirection, added: string): PaneLayout {
  if (typeof layout === 'string') return layout === session ? { direction, ratio: 0.5, first: layout, second: added } : layout
  return {
    ...layout,
    first: withPaneSplit(layout.first, session, direction, added),
    second: withPaneSplit(layout.second, session, direction, added),
  }
}

// The pane beside the one taken out has its space, and taking out the last leaves nothing.
export function withoutPane(layout: PaneLayout, session: string): PaneLayout | null {
  if (typeof layout === 'string') return layout === session ? null : layout
  const first = withoutPane(layout.first, session)
  const second = withoutPane(layout.second, session)
  if (first === null || second === null) return first ?? second
  return { ...layout, first, second }
}

export function withSplitRatio(layout: PaneLayout, path: string, ratio: number): PaneLayout {
  if (typeof layout === 'string') return layout
  if (path === '') return { ...layout, ratio }
  const side = path[0] === '1' ? 'first' : 'second'
  return { ...layout, [side]: withSplitRatio(layout[side], path.slice(1), ratio) }
}

// Flat rather than nested, so a page can draw each shell in one list and a split moves the others without remounting them.
export function placed(layout: PaneLayout, rect: PaneRect = WHOLE, path = ''): { panes: PlacedPane[]; splits: PlacedSplit[] } {
  if (typeof layout === 'string') return { panes: [{ session: layout, rect }], splits: [] }
  const { direction, ratio } = layout
  const first = direction === 'right' ? { ...rect, width: rect.width * ratio } : { ...rect, height: rect.height * ratio }
  const second =
    direction === 'right'
      ? { ...rect, left: rect.left + first.width, width: rect.width - first.width }
      : { ...rect, top: rect.top + first.height, height: rect.height - first.height }
  const before = placed(layout.first, first, `${path}1`)
  const after = placed(layout.second, second, `${path}2`)
  return {
    panes: [...before.panes, ...after.panes],
    splits: [{ path, direction, first, second }, ...before.splits, ...after.splits],
  }
}

export function isPaneLayout(value: unknown): value is PaneLayout {
  if (typeof value === 'string') return true
  return (
    isRecord(value) &&
    (value.direction === 'right' || value.direction === 'down') &&
    typeof value.ratio === 'number' &&
    value.ratio > 0 &&
    value.ratio < 1 &&
    isPaneLayout(value.first) &&
    isPaneLayout(value.second)
  )
}
