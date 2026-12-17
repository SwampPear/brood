import { describe, expect, it } from 'vitest'
import { boundsOf, movesOf, nearestSide } from '@/canvas/Flow'

describe('nearest side', () => {
  const shape = { x: 100, y: 100, width: 200, height: 100 }

  it('takes the side whose midpoint is closest to the point', () => {
    expect(nearestSide(shape, { x: 200, y: 105 })).toBe('top')
    expect(nearestSide(shape, { x: 290, y: 150 })).toBe('right')
    expect(nearestSide(shape, { x: 200, y: 195 })).toBe('bottom')
    expect(nearestSide(shape, { x: 110, y: 150 })).toBe('left')
  })

  it('works for points outside the shape', () => {
    expect(nearestSide(shape, { x: 500, y: 140 })).toBe('right')
    expect(nearestSide(shape, { x: 220, y: 0 })).toBe('top')
  })
})

describe('moves', () => {
  it('takes each box once, its place and its size together, and leaves out what moved none', () => {
    expect(
      movesOf([
        { id: 'a', type: 'position', position: { x: 1, y: 2 } },
        { id: 'a', type: 'dimensions', dimensions: { width: 3, height: 4 }, resizing: true },
        { id: 'b', type: 'dimensions', dimensions: { width: 5, height: 6 } },
        { id: 'c', type: 'select', selected: true },
      ]),
    ).toEqual([{ id: 'a', x: 1, y: 2, width: 3, height: 4 }])
  })
})

describe('bounds', () => {
  it('holds every box', () => {
    const boxes = [
      { x: 0, y: 0, width: 10, height: 10 },
      { x: 100, y: -50, width: 20, height: 30 },
    ]
    expect(boundsOf(boxes)).toEqual({ x: 0, y: -50, width: 120, height: 60 })
  })
})
