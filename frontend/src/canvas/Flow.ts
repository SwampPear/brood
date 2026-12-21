import type { NodeChange } from '@xyflow/react'
import type { Box, Move, Point, Side } from './Model'

// The boxes a drag or resize moved, with each box's changes in one.
export function movesOf(changes: NodeChange[]): Move[] {
  const moves = new Map<string, Move>()
  const add = (move: Move) => moves.set(move.id, { ...moves.get(move.id), ...move })
  for (const change of changes) {
    if (change.type === 'position' && change.position) add({ id: change.id, x: change.position.x, y: change.position.y })
    if (change.type === 'dimensions' && change.dimensions && change.resizing)
      add({ id: change.id, width: change.dimensions.width, height: change.dimensions.height })
  }
  return [...moves.values()]
}

// The side nearest the point where a line was dropped onto a box's body.
export function nearestSide(box: Box, point: Point): Side {
  const centreX = box.x + box.width / 2
  const centreY = box.y + box.height / 2
  const midpoints: [Side, number, number][] = [
    ['top', centreX, box.y],
    ['right', box.x + box.width, centreY],
    ['bottom', centreX, box.y + box.height],
    ['left', box.x, centreY],
  ]
  const distanceTo = ([, x, y]: [Side, number, number]) => Math.hypot(x - point.x, y - point.y)
  return midpoints.reduce((nearest, midpoint) => (distanceTo(midpoint) < distanceTo(nearest) ? midpoint : nearest))[0]
}

export function boundsOf(boxes: Box[]): Box {
  const x = Math.min(...boxes.map((box) => box.x))
  const y = Math.min(...boxes.map((box) => box.y))
  const right = Math.max(...boxes.map((box) => box.x + box.width))
  const bottom = Math.max(...boxes.map((box) => box.y + box.height))
  return { x, y, width: right - x, height: bottom - y }
}
