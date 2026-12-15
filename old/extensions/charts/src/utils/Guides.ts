export interface Box {
  x: number
  y: number
  width: number
  height: number
}

export interface Guide {
  axis: 'x' | 'y'
  at: number
}

const SAME_COORDINATE = 1e-6

const anchorsOf = (start: number, length: number) => [start, start + length / 2, start + length]

function alignAxis(axis: Guide['axis'], start: number, length: number, otherAnchors: number[], reach: number): { start: number; guides: Guide[] } {
  let shift: number | undefined
  for (const anchor of anchorsOf(start, length))
    for (const other of otherAnchors) {
      const distance = other - anchor
      if (Math.abs(distance) <= reach && (shift === undefined || Math.abs(distance) < Math.abs(shift))) shift = distance
    }
  if (shift === undefined) return { start, guides: [] }
  const aligned = start + shift
  const alignedAnchors = anchorsOf(aligned, length)
  const met = otherAnchors.filter((other) => alignedAnchors.some((anchor) => Math.abs(anchor - other) < SAME_COORDINATE))
  return { start: aligned, guides: [...new Set(met)].map((at) => ({ axis, at })) }
}

// The guides a dragged box meets on the others' edges and centres within `reach`, and the position snapped onto them.
export function guidesFor(dragged: Box, others: Box[], reach: number): { guides: Guide[]; x: number; y: number } {
  const alongX = alignAxis(
    'x',
    dragged.x,
    dragged.width,
    others.flatMap((other) => anchorsOf(other.x, other.width)),
    reach,
  )
  const alongY = alignAxis(
    'y',
    dragged.y,
    dragged.height,
    others.flatMap((other) => anchorsOf(other.y, other.height)),
    reach,
  )
  return { guides: [...alongX.guides, ...alongY.guides], x: alongX.start, y: alongY.start }
}
