import { createContext, useContext } from 'react'

export interface Editing {
  id: string
  startWith?: string
}

// What a shape or line on the canvas can ask of the chart around it.
export interface ChartActions {
  editing: Editing | null
  onlySelectedShape: string | null
  startEditing: (editing: Editing) => void
  setShapeText: (id: string, text: string) => void
  setLineText: (id: string, text: string) => void
  startGesture: () => void
  finishGesture: () => void
}

export const ChartActionsContext = createContext<ChartActions | null>(null)

export function useChartActions(): ChartActions {
  const actions = useContext(ChartActionsContext)
  if (actions === null) throw new Error('A shape or line is drawn outside a chart canvas.')
  return actions
}
