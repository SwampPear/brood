import { readFileSync } from 'node:fs'
import { movesOf } from '@canvas/Flow'
import type { NodeChange } from '@xyflow/react'
import { describe, expect, it } from 'vitest'
import { parseChart } from '@/utils/Chart'
import { CHART_MODEL } from '@/utils/ChartModel'
import { toFlow } from '@/utils/Flow'

const chart = parseChart(readFileSync(new URL('./fixtures/flow.chart', import.meta.url), 'utf8'))
const withNodeChanges = (changes: NodeChange[]) => CHART_MODEL.withMoves(chart, movesOf(changes))

describe('the canvas on a chart', () => {
  it('moves a dragged shape, and gives back the same chart for a round trip with no changes', () => {
    const moved = withNodeChanges([{ id: 'a1b2c3d4', type: 'position', position: { x: 32, y: 48 }, dragging: true }])
    expect(moved.shapes[0]).toMatchObject({ x: 32, y: 48, width: 160, height: 64 })
    expect(moved.lines).toBe(chart.lines)
    expect(withNodeChanges([])).toEqual(chart)
  })

  it('reads every node of the flow back into the same shapes', () => {
    const { nodes } = toFlow(chart, new Set())
    const changes: NodeChange[] = nodes.map((node) => ({ id: node.id, type: 'position', position: node.position }))
    expect(withNodeChanges(changes)).toEqual(chart)
  })

  it('ignores a position change with no position', () => {
    expect(withNodeChanges([{ id: 'a1b2c3d4', type: 'position', dragging: false }])).toEqual(chart)
  })

  it('resizes a shape only while resizing, and moves it for a resize from the top or left', () => {
    const resized = withNodeChanges([
      { id: 'a1b2c3d4', type: 'position', position: { x: -32, y: -16 } },
      { id: 'a1b2c3d4', type: 'dimensions', dimensions: { width: 192, height: 80 }, resizing: true },
    ])
    expect(resized.shapes[0]).toMatchObject({ x: -32, y: -16, width: 192, height: 80 })
    const measured = withNodeChanges([{ id: 'a1b2c3d4', type: 'dimensions', dimensions: { width: 161, height: 65 } }])
    expect(measured).toEqual(chart)
  })

  it('removes a deleted shape with its lines, and a deleted line alone', () => {
    const withoutShape = CHART_MODEL.without(chart, ['c9d0e1f2'])
    expect(withoutShape.shapes.map((shape) => shape.id)).toEqual(['a1b2c3d4', 'e5f6a7b8'])
    expect(withoutShape.lines.map((line) => line.id)).toEqual(['0a1b2c3d'])
    const withoutLine = CHART_MODEL.without(chart, ['0a1b2c3d'])
    expect(withoutLine.shapes).toEqual(chart.shapes)
    expect(withoutLine.lines.map((line) => line.id)).toEqual(['4e5f6a7b'])
  })

  it('writes text to the shape or the line it was typed in', () => {
    expect(CHART_MODEL.withText(chart, 'a1b2c3d4', 'Go').document.shapes[0].text).toBe('Go')
    expect(CHART_MODEL.withText(chart, '0a1b2c3d', 'yes').document.lines[0].text).toBe('yes')
  })

  it('selects what it adds', () => {
    const { document, selected } = CHART_MODEL.withInserted(chart, { kind: 'note', at: { x: 0, y: 0 }, dropped: true, selected: null })
    expect(selected).toEqual([document.shapes.at(-1)?.id])
  })
})
