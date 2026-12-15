import { createContext, useContext } from 'react'

export interface Editing {
  id: string
  startWith?: string
}

// What a box or link drawn on a canvas can ask of it.
export interface CanvasActions {
  editing: Editing | null // Whose text is being edited.
  onlySelectedBox: string | null
  startEditing: (editing: Editing) => void
  setText: (id: string, text: string) => void
  startGesture: () => void
  finishGesture: () => void
}

export const CanvasActionsContext = createContext<CanvasActions | null>(null)

export function useCanvasActions(): CanvasActions {
  const actions = useContext(CanvasActionsContext)
  if (actions === null) throw new Error('A box or link is drawn outside a canvas.')
  return actions
}
