import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { parseChart } from '@/utils/Chart'
import { toFlow } from '@/utils/Flow'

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
      ariaLabel: 'Line from Start to Ready?\nCheck twice',
      selected: false,
    })
    expect(edges[1].selected).toBe(true)
  })
})
