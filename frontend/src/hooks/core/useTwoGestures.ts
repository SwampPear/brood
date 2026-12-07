'use client'

import type { MouseEvent } from 'react'
import { useTimeout } from './useTimeout'

// The usual OS double-click window, so a deliberate double click is not read as a pick.
const DOUBLE_CLICK_MS = 500

interface TwoGestures {
  onSelect: () => void
  onSecondClick?: () => void
}

export function useTwoGestures(action: TwoGestures) {
  const waiting = useTimeout()

  if (!action.onSecondClick) return { onSelect: action.onSelect }
  return {
    onSelect: (event: Event) => event.preventDefault(),
    onClick: (event: MouseEvent) => {
      waiting.stop()
      if (event.detail > 1) action.onSecondClick?.()
      else waiting.start(action.onSelect, DOUBLE_CLICK_MS)
    },
    // A right click is not a pick, so the waiting select is dropped, and the browser's own menu is refused so ours is not buried under it.
    onContextMenu: (event: MouseEvent) => {
      event.preventDefault()
      waiting.stop()
      action.onSecondClick?.()
    },
  }
}
