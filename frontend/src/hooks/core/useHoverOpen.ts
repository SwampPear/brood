'use client'

import { useTimeout } from './useTimeout'

// Long enough to cross the few pixels between a trigger and the surface under it, short enough that a menu walked away from does not linger.
const HOVER_GRACE_MS = 140

// The surface is portaled below the trigger, so the pointer leaves the trigger on its way there; the grace keeps the menu open under the hand reaching for it, and entering the surface cancels it.
export function useHoverOpen(enabled: boolean, tell: (open: boolean) => void) {
  const leaving = useTimeout()
  if (!enabled) return {}
  return {
    onPointerEnter: () => {
      leaving.stop()
      tell(true)
    },
    onPointerLeave: () => leaving.start(() => tell(false), HOVER_GRACE_MS),
  }
}
