import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { parseChart } from '@/utils/Chart'
import { copyOf, pasted } from '@/utils/Clipboard'

const chart = parseChart(readFileSync(new URL('./fixtures/flow.chart', import.meta.url), 'utf8'))

describe('clipboard', () => {
  it('copies the shapes and only the lines with both ends among them', () => {
    const copied = copyOf(chart, ['a1b2c3d4', 'e5f6a7b8'])
    expect(copied.shapes.map((shape) => shape.id)).toEqual(['a1b2c3d4', 'e5f6a7b8'])
    expect(copied.lines.map((line) => line.id)).toEqual(['0a1b2c3d'])
    expect(copyOf(chart, ['e5f6a7b8']).lines).toEqual([])
  })

  it('copies deeply, so editing the chart later does not change the copy', () => {
    const copied = copyOf(chart, ['e5f6a7b8'])
    expect(copied.shapes[0]).toEqual(chart.shapes[1])
    expect(copied.shapes[0]).not.toBe(chart.shapes[1])
    expect(copied.shapes[0].style).not.toBe(chart.shapes[1].style)
  })

  it('pastes with fresh ids, lines joined to the new shapes, offset, at the end', () => {
    const copied = copyOf(chart, ['a1b2c3d4', 'e5f6a7b8'])
    const { chart: after, ids } = pasted(chart, copied, 16)
    expect(after.shapes.slice(0, 3)).toEqual(chart.shapes)
    expect(after.shapes.slice(3).map((shape) => shape.id)).toEqual(ids)
    expect(ids).toHaveLength(2)
    for (const id of ids) {
      expect(id).toMatch(/^[0-9a-f]{8}$/)
      expect(chart.shapes.map((shape) => shape.id)).not.toContain(id)
    }
    expect(after.shapes[3]).toMatchObject({ kind: 'terminator', x: 16, y: 16, text: 'Start' })
    expect(after.shapes[4]).toMatchObject({ kind: 'decision', x: 256, y: 0, style: chart.shapes[1].style })
    const line = after.lines[2]
    expect(line.id).not.toBe('0a1b2c3d')
    expect(line).toMatchObject({ from: { shape: ids[0], side: 'right' }, to: { shape: ids[1], side: 'left' }, kind: 'orthogonal', arrows: 'end' })
    expect(parseChart(JSON.stringify(after))).toEqual(after)
  })

  it('pastes the same copy twice as two sets of shapes', () => {
    const copied = copyOf(chart, ['a1b2c3d4'])
    const once = pasted(chart, copied, 16)
    const twice = pasted(once.chart, copied, 32)
    expect(twice.chart.shapes).toHaveLength(5)
    expect(twice.ids).not.toEqual(once.ids)
    expect(twice.chart.shapes[4]).toMatchObject({ x: 32, y: 32 })
  })

  it('refuses a copy whose line joins a shape that was not copied', () => {
    const broken = { shapes: [], lines: copyOf(chart, ['a1b2c3d4', 'e5f6a7b8']).lines }
    expect(() => pasted(chart, broken, 16)).toThrow('A copied line joins the shape "a1b2c3d4", which was not copied.')
  })
})
