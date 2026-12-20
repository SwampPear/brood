import { getViewportForBounds, useReactFlow } from '@xyflow/react'
import { type RefObject, useEffect, useRef } from 'react'
import { boundsOf } from './Flow'
import type { Box } from './Model'

const LEAST_ZOOM = 0.2
const PADDING = { left: '56px', top: '24px', right: '24px', bottom: '24px' } as const // Clear of the controls and the add button on the left.

function holds(view: Box, { x, y, width, height }: Box) {
  return x >= view.x && y >= view.y && x + width <= view.x + view.width && y + height <= view.y + view.height
}

// Keeps every box in view until the person moves the view: as the canvas first has room, since one in a hidden tab has none, and as that room changes. `fitAdded` is for after a step that added boxes: it fits them all if one is out of view, or was the first.
export function useFittedView(canvas: RefObject<HTMLElement | null>, boxes: Box[], mostZoom: number) {
  const flow = useReactFlow()
  const wasMoved = useRef(false)
  const boxesNow = useRef(boxes)
  boxesNow.current = boxes

  function fit(shown: Box[]) {
    const room = canvas.current
    if (!room || room.clientWidth === 0 || shown.length === 0) return
    wasMoved.current = false
    void flow.setViewport(getViewportForBounds(boundsOf(shown), room.clientWidth, room.clientHeight, LEAST_ZOOM, mostZoom, PADDING))
  }

  useEffect(() => {
    if (canvas.current === null) return
    const observer = new ResizeObserver(() => wasMoved.current || fit(boxesNow.current))
    observer.observe(canvas.current)
    return () => observer.disconnect()
  }, [])

  return {
    onViewMoved: () => {
      wasMoved.current = true
    },
    fitAdded: (shown: Box[]) => {
      const room = canvas.current
      if (!room) return
      const { x, y, zoom } = flow.getViewport()
      const view = { x: -x / zoom, y: -y / zoom, width: room.clientWidth / zoom, height: room.clientHeight / zoom }
      if (boxesNow.current.length === 0 || shown.some((box) => !holds(view, box))) fit(shown)
    },
  }
}
