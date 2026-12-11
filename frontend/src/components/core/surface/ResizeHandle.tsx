'use client'

import type { KeyboardEvent, PointerEvent } from 'react'
import { clampPanelSize } from '@/utils/core/PanelSizes'
import { cx } from '@/utils/core/Cx'

const STEP = 16
const LARGE_STEP = 64

// Which edge of its panel the handle sits on; the panel grows away from that edge's opposite side.
type ResizeEdge = 'right' | 'top'

const LOOKS: Record<ResizeEdge, { orientation: 'vertical' | 'horizontal'; cursor: string; place: string; grow: string; shrink: string }> = {
  right: {
    orientation: 'vertical',
    cursor: 'col-resize',
    place: 'inset-y-0 -right-1.5 w-2 cursor-col-resize after:inset-y-0 after:left-[3px] after:w-0.5',
    grow: 'ArrowRight',
    shrink: 'ArrowLeft',
  },
  top: {
    orientation: 'horizontal',
    cursor: 'row-resize',
    place: 'inset-x-0 -top-1.5 h-2 cursor-row-resize after:inset-x-0 after:top-[3px] after:h-0.5',
    grow: 'ArrowUp',
    shrink: 'ArrowDown',
  },
}

interface ResizeHandleProps {
  label: string
  edge: ResizeEdge
  size: number
  min: number
  max: number
  onResize: (size: number) => void
  onReset: () => void
}

// Invisible and centred on the gutter beside its panel, which must be positioned: only the cursor shows it, and a ring shows it to the keyboard.
export function ResizeHandle({ label, edge, size, min, max, onResize, onReset }: ResizeHandleProps) {
  const look = LOOKS[edge]
  const resizeTo = (next: number) => onResize(clampPanelSize(next, min, max))

  function startDrag(event: PointerEvent<HTMLDivElement>) {
    if (event.button !== 0) return
    const start = edge === 'right' ? event.clientX : event.clientY
    const startSize = size
    const handle = event.currentTarget
    handle.setPointerCapture(event.pointerId)
    // Held on the body for the length of the drag, so the cursor does not flicker off the handle and nothing behind it is selected.
    document.body.style.cursor = look.cursor
    document.body.style.userSelect = 'none'
    const move = (moved: globalThis.PointerEvent) => resizeTo(startSize + (edge === 'right' ? moved.clientX - start : start - moved.clientY))
    const stop = () => {
      document.body.style.cursor = ''
      document.body.style.userSelect = ''
      handle.removeEventListener('pointermove', move)
      handle.removeEventListener('lostpointercapture', stop)
    }
    handle.addEventListener('pointermove', move)
    handle.addEventListener('lostpointercapture', stop)
  }

  function onKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    const step = event.shiftKey ? LARGE_STEP : STEP
    const next = { [look.grow]: size + step, [look.shrink]: size - step, Home: min, End: max }[event.key]
    if (next === undefined) return
    event.preventDefault()
    resizeTo(next)
  }

  return (
    <div
      className={cx('absolute z-10 touch-none outline-none after:absolute after:rounded-full focus-visible:after:bg-accent', look.place)}
      role="separator"
      tabIndex={0}
      aria-label={label}
      aria-orientation={look.orientation}
      aria-valuenow={size}
      aria-valuemin={min}
      aria-valuemax={max}
      onPointerDown={startDrag}
      onKeyDown={onKeyDown}
      onDoubleClick={onReset}
    />
  )
}
