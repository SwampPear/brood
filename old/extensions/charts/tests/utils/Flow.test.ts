import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import type { Shape } from '@/types/Chart'
import { parseChart } from '@/utils/Chart'
import { type LineFlowEdge, type ShapeFlowNode, nearestSide, toFlow, withEdgeChanges, withNodeChanges } from '@/utils/Flow'
import type { EdgeChange, NodeChange } from '@xyflow/react'

const chart = parseChart(readFileSync(new URL('./fixtures/flow.chart', import.meta.url), 'utf8'))

describe('chart to React Flow', () => {
  it('makes a shape node for each shape, in order, with its box and selection', () => {
    const { nodes } = toFlow(chart, new Set(['e5f6a7b8']))
    expect(nodes.map((node) => node.id)).toEqual(['a1b2c3d4', 'e5f6a7b8', 'c9d0e1f2'])
    expect(nodes[1]).toEqual({
      id: 'e5f6a7b8',
      type: 'shape',
      position: { x: 240, y: -16 },
      width: 160,
      height: 96,
      measured: { width: 160, height: 96 },
      data: { shape: chart.shapes[1] },
      selected: true,
    })
    expect(nodes[0].selected).toBe(false)
  })

  it('makes a line edge for each line, joining the shapes at their side handles', () => {
    const { edges } = toFlow(chart, new Set(['4e5f6a7b']))
    expect(edges[0]).toEqual({
      id: '0a1b2c3d',
      type: 'line',
      source: 'a1b2c3d4',
      target: 'e5f6a7b8',
      sourceHandle: 'right',
      targetHandle: 'left',
      data: { line: chart.lines[0] },
      selected: false,
    })
    expect(edges[1].selected).toBe(true)
  })
})

describe('React Flow changes to chart', () => {
  it('moves a dragged shape, and gives back the same chart for a round trip with no changes', () => {
    const moved = withNodeChanges(chart, [{ id: 'a1b2c3d4', type: 'position', position: { x: 32, y: 48 }, dragging: true }])
    expect(moved.shapes[0]).toMatchObject({ x: 32, y: 48, width: 160, height: 64 })
    expect(moved.lines).toBe(chart.lines)
    expect(withNodeChanges(chart, [])).toBe(chart)
  })

  it('reads every node of the flow back into the same shapes', () => {
    const { nodes } = toFlow(chart, new Set())
    const changes: NodeChange<ShapeFlowNode>[] = nodes.map((node) => ({ id: node.id, type: 'position', position: node.position }))
    expect(withNodeChanges(chart, changes)).toEqual(chart)
  })

  it('ignores a position change with no position', () => {
    expect(withNodeChanges(chart, [{ id: 'a1b2c3d4', type: 'position', dragging: false }])).toEqual(chart)
  })

  it('resizes a shape only while resizing, and moves it for a resize from the top or left', () => {
    const resized = withNodeChanges(chart, [
      { id: 'a1b2c3d4', type: 'position', position: { x: -32, y: -16 } },
      { id: 'a1b2c3d4', type: 'dimensions', dimensions: { width: 192, height: 80 }, resizing: true },
    ])
    expect(resized.shapes[0]).toMatchObject({ x: -32, y: -16, width: 192, height: 80 })
    const measured = withNodeChanges(chart, [{ id: 'a1b2c3d4', type: 'dimensions', dimensions: { width: 161, height: 65 } }])
    expect(measured).toEqual(chart)
  })

  it('removes a deleted shape and its lines, and ignores selection', () => {
    const removed = withNodeChanges(chart, [
      { id: 'c9d0e1f2', type: 'select', selected: true },
      { id: 'c9d0e1f2', type: 'remove' },
    ])
    expect(removed.shapes.map((shape) => shape.id)).toEqual(['a1b2c3d4', 'e5f6a7b8'])
    expect(removed.lines.map((line) => line.id)).toEqual(['0a1b2c3d'])
    expect(withNodeChanges(chart, [{ id: 'a1b2c3d4', type: 'select', selected: true }])).toEqual(chart)
  })

  it('removes a deleted line and ignores selection of lines', () => {
    const changes: EdgeChange<LineFlowEdge>[] = [
      { id: '0a1b2c3d', type: 'remove' },
      { id: '4e5f6a7b', type: 'select', selected: true },
    ]
    expect(withEdgeChanges(chart, changes).lines.map((line) => line.id)).toEqual(['4e5f6a7b'])
    expect(withEdgeChanges(chart, [{ id: '4e5f6a7b', type: 'select', selected: false }])).toBe(chart)
  })
})

describe('nearest side', () => {
  const shape: Shape = { id: 's', kind: 'process', x: 100, y: 100, width: 200, height: 100, text: '', style: {} }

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
