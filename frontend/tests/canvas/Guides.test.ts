import { describe, expect, it } from 'vitest'
import { guidesFor } from '@/canvas/Guides'
import type { Box } from '@/canvas/Model'

const other: Box = { x: 100, y: 100, width: 100, height: 50 }

describe('alignment guides', () => {
  it('snaps a left edge onto another left edge within reach', () => {
    expect(guidesFor({ x: 104, y: 300, width: 40, height: 40 }, [other], 8)).toEqual({ guides: [{ axis: 'x', at: 100 }], x: 100, y: 300 })
  })

  it('snaps centres onto centres', () => {
    const dragged = { x: 133, y: 107, width: 40, height: 30 }
    expect(guidesFor(dragged, [other], 8)).toEqual({
      guides: [
        { axis: 'x', at: 150 },
        { axis: 'y', at: 125 },
      ],
      x: 130,
      y: 110,
    })
  })

  it('snaps a left edge onto another right edge, and a top onto a bottom', () => {
    expect(guidesFor({ x: 197, y: 154, width: 20, height: 20 }, [other], 5)).toEqual({
      guides: [
        { axis: 'x', at: 200 },
        { axis: 'y', at: 150 },
      ],
      x: 200,
      y: 150,
    })
  })

  it('leaves the position alone with no guides outside reach', () => {
    expect(guidesFor({ x: 400, y: 400, width: 40, height: 40 }, [other], 8)).toEqual({ guides: [], x: 400, y: 400 })
    expect(guidesFor({ x: 109, y: 400, width: 10, height: 40 }, [other], 8)).toEqual({ guides: [], x: 109, y: 400 })
    expect(guidesFor({ x: 109, y: 400, width: 40, height: 40 }, [], 8)).toEqual({ guides: [], x: 109, y: 400 })
  })

  it('takes the nearest match among several boxes', () => {
    const near: Box = { x: 302, y: 0, width: 10, height: 10 }
    const nearer: Box = { x: 299, y: 0, width: 10, height: 10 }
    expect(guidesFor({ x: 300, y: 500, width: 10, height: 10 }, [near, nearer], 8)).toMatchObject({ x: 299 })
  })

  it('shows a guide at every edge that lines up once snapped', () => {
    expect(guidesFor({ x: 103, y: 300, width: 100, height: 40 }, [other], 8).guides).toEqual([
      { axis: 'x', at: 100 },
      { axis: 'x', at: 150 },
      { axis: 'x', at: 200 },
    ])
  })
})
