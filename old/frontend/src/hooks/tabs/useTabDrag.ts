'use client'

import { useState, type DragEvent } from 'react'
import type { TabSide } from '@/types/Tab'

// A type of its own rather than text/plain, which an editor would take as text dropped into it.
const TAB_DRAG_TYPE = 'application/x-brood-tab'

interface TabDropTarget {
  id: string
  side: TabSide
}

export interface TabDrag {
  dragging: string | null
  target: TabDropTarget | null
  start(event: DragEvent, id: string): void
  overTab(event: DragEvent, id: string): void
  overTabs(event: DragEvent): void
  overStrip(event: DragEvent): void
  leaveStrip(event: DragEvent): void
  drop(event: DragEvent): void
  end(): void
}

export function useTabDrag(shownIds: string[], onMove: (id: string, besideId: string, side: TabSide) => void): TabDrag {
  const [dragging, setDragging] = useState<string | null>(null)
  const [target, setTarget] = useState<TabDropTarget | null>(null)

  function end() {
    setDragging(null)
    setTarget(null)
  }

  // A tab that closes mid-drag leaves the page, and its drag-end with it.
  if (dragging !== null && !shownIds.includes(dragging)) end()

  function aim(id: string, side: TabSide) {
    if (id === dragging) return setTarget(null)
    if (target?.id !== id || target.side !== side) setTarget({ id, side })
  }

  // The browser allows a drop only where the default was prevented.
  function claim(event: DragEvent) {
    event.preventDefault()
    event.dataTransfer.dropEffect = 'move'
  }

  return {
    dragging,
    target,

    start(event, id) {
      event.dataTransfer.effectAllowed = 'move'
      event.dataTransfer.setData(TAB_DRAG_TYPE, id)
      setDragging(id)
    },

    overTab(event, id) {
      if (dragging === null) return
      const { left, width } = event.currentTarget.getBoundingClientRect()
      aim(id, event.clientX < left + width / 2 ? 'before' : 'after')
    },

    // A gap between tabs keeps the place last aimed at.
    overTabs(event) {
      if (dragging === null) return
      event.stopPropagation()
      claim(event)
    },

    // Past the tabs is after the last one.
    overStrip(event) {
      const last = shownIds.at(-1)
      if (dragging === null || last === undefined) return
      claim(event)
      aim(last, 'after')
    },

    // Drag-leave also fires stepping from one tab onto another.
    leaveStrip(event) {
      const to = event.relatedTarget
      if (to instanceof Node && event.currentTarget.contains(to)) return
      setTarget(null)
    },

    drop(event) {
      if (dragging === null) return
      event.preventDefault()
      end()
      if (target) onMove(dragging, target.id, target.side)
    },

    end,
  }
}
