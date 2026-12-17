import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import { GRID } from '@canvas/Model'
import type { Line } from '@/types/Chart'
import {
  bringToFront,
  insertLine,
  insertShape,
  newId,
  parseChart,
  removeLines,
  removeShapes,
  sendToBack,
  serializeChart,
  snap,
  updateLines,
  updateShapes,
} from '@/utils/Chart'

const WRITTEN = readFileSync(new URL('./fixtures/flow.chart', import.meta.url), 'utf8')

const idsOf = (items: { id: string }[]) => items.map((item) => item.id)

describe('chart format', () => {
  it('writes an unedited chart back byte for byte', () => {
    expect(serializeChart(parseChart(WRITTEN))).toBe(WRITTEN)
  })

  it('reads an empty file as an empty chart', () => {
    expect(parseChart('')).toEqual({ version: 1, shapes: [], lines: [] })
    expect(parseChart('  \n')).toEqual({ version: 1, shapes: [], lines: [] })
  })

  it('does not share one empty chart between files', () => {
    const first = parseChart('')
    first.shapes.push(parseChart(WRITTEN).shapes[0])
    expect(parseChart('').shapes).toEqual([])
  })

  it('refuses a shape or line with a missing or unknown field, naming which', () => {
    const shape = { id: 'a', kind: 'process', x: 0, y: 0, width: 160, height: 80, text: '', style: {} }
    const line = {
      id: 'l',
      from: { shape: 'a', side: 'right' },
      to: { shape: 'a', side: 'left' },
      kind: 'orthogonal',
      arrows: 'end',
      text: '',
      style: {},
    }
    const chartWith = (shapes: unknown[], lines: unknown[] = []) => JSON.stringify({ version: 1, shapes, lines })
    expect(() => parseChart(chartWith([{ ...shape, kind: 'star' }]))).toThrow('Shape 1 has the kind "star", which charts do not draw.')
    expect(() => parseChart(chartWith([shape, { ...shape, id: 'b', width: '160' }]))).toThrow('Shape 2 needs x, y, width and height as numbers.')
    expect(() => parseChart(chartWith([shape], [{ ...line, from: undefined }]))).toThrow('Line 1 needs a from with a shape and a side.')
    expect(() => parseChart(chartWith([shape], [{ ...line, arrows: 'start' }]))).toThrow(
      'Line 1 has the arrows "start", which must be none, end or both.',
    )
  })

  it('refuses broken JSON, other versions, missing lists and loose lines, saying why', () => {
    expect(() => parseChart('{')).toThrow(/not valid JSON/)
    expect(() => parseChart('[]')).toThrow('This chart is not a JSON object.')
    expect(() => parseChart('{"version": 2, "shapes": [], "lines": []}')).toThrow('This chart is version 2; only version 1 opens.')
    expect(() => parseChart('{"shapes": [], "lines": []}')).toThrow('This chart is version undefined; only version 1 opens.')
    expect(() => parseChart('{"version": 1, "shapes": []}')).toThrow('This chart has no list of shapes or of lines.')
    expect(() => parseChart('{"version": 1, "shapes": {}, "lines": []}')).toThrow('This chart has no list of shapes or of lines.')
    const loose = { ...parseChart(WRITTEN), shapes: parseChart(WRITTEN).shapes.slice(1) }
    expect(() => parseChart(JSON.stringify(loose))).toThrow('The line "0a1b2c3d" joins a shape that is not there.')
  })

  it('writes fields in the order of the format and leaves out absent style keys', () => {
    const chart = parseChart(
      '{"lines": [], "shapes": [{"style": {"textSize": 12, "fill": "opal-red"}, "text": "", "height": 80, "width": 160, "y": 0, "x": 0, "kind": "process", "id": "s"}], "version": 1}',
    )
    expect(serializeChart(chart)).toBe(
      '{\n  "version": 1,\n  "shapes": [\n    {\n      "id": "s",\n      "kind": "process",\n      "x": 0,\n      "y": 0,\n      "width": 160,\n      "height": 80,\n      "text": "",\n      "style": {\n        "fill": "opal-red",\n        "textSize": 12\n      }\n    }\n  ],\n  "lines": []\n}\n',
    )
  })

  it('writes an empty chart as a chart with empty lists', () => {
    expect(serializeChart(parseChart(''))).toBe('{\n  "version": 1,\n  "shapes": [],\n  "lines": []\n}\n')
  })
})

describe('ids and grid', () => {
  it('makes 8 hex character ids that differ', () => {
    expect(newId()).toMatch(/^[0-9a-f]{8}$/)
    expect(newId()).not.toBe(newId())
  })

  it('snaps to the nearest grid step', () => {
    expect(GRID).toBe(16)
    expect(snap(0)).toBe(0)
    expect(snap(7)).toBe(0)
    expect(snap(8)).toBe(16)
    expect(snap(25)).toBe(32)
    expect(snap(-9)).toBe(-16)
  })
})

describe('shape operations', () => {
  const chart = parseChart(WRITTEN)

  it('inserts a shape centred on the point, snapped, with its kind size, no text and no style', () => {
    const inserted = insertShape(chart, 'process', { x: 103, y: 205 })
    expect(idsOf(inserted.shapes).slice(0, -1)).toEqual(idsOf(chart.shapes))
    const shape = inserted.shapes.at(-1)
    expect(shape).toMatchObject({ kind: 'process', x: 16, y: 160, width: 160, height: 80, text: '', style: {} })
    expect(shape?.id).toMatch(/^[0-9a-f]{8}$/)
    expect(insertShape(chart, 'decision', { x: 0, y: 0 }).shapes.at(-1)).toMatchObject({ width: 160, height: 96 })
    expect(insertShape(chart, 'note', { x: 0, y: 0 }).shapes.at(-1)).toMatchObject({ width: 160, height: 160 })
  })

  it('places every kind on the grid', () => {
    for (const kind of ['process', 'terminator', 'decision', 'data', 'database', 'document', 'text', 'note'] as const) {
      const shape = insertShape(parseChart(''), kind, { x: 333, y: 517 }).shapes[0]
      expect([shape.x % GRID, shape.y % GRID]).toEqual([0, 0])
    }
  })

  it('does not change the chart it was given', () => {
    const before = serializeChart(chart)
    insertShape(chart, 'text', { x: 0, y: 0 })
    removeShapes(chart, [chart.shapes[0].id])
    bringToFront(chart, [chart.shapes[0].id])
    updateShapes(chart, [{ ...chart.shapes[0], text: 'changed' }])
    expect(serializeChart(chart)).toBe(before)
  })

  it('replaces shapes by id and ignores ids that are not there', () => {
    const updated = updateShapes(chart, [
      { ...chart.shapes[1], text: 'Done?' },
      { ...chart.shapes[0], id: 'nowhere', text: 'lost' },
    ])
    expect(updated.shapes.map((shape) => shape.text)).toEqual(['Start', 'Done?', 'Café ✓'])
    expect(updated.shapes[0]).toBe(chart.shapes[0])
  })

  it('drops the lines of a removed shape', () => {
    const removed = removeShapes(chart, ['e5f6a7b8'])
    expect(idsOf(removed.shapes)).toEqual(['a1b2c3d4', 'c9d0e1f2'])
    expect(removed.lines).toEqual([])
    expect(removeShapes(chart, ['c9d0e1f2']).lines.map((line) => line.id)).toEqual(['0a1b2c3d'])
  })

  it('brings shapes to the front and sends them to the back, keeping their order among themselves', () => {
    expect(idsOf(bringToFront(chart, ['c9d0e1f2', 'a1b2c3d4']).shapes)).toEqual(['e5f6a7b8', 'a1b2c3d4', 'c9d0e1f2'])
    expect(idsOf(sendToBack(chart, ['c9d0e1f2', 'e5f6a7b8']).shapes)).toEqual(['e5f6a7b8', 'c9d0e1f2', 'a1b2c3d4'])
    expect(idsOf(bringToFront(chart, []).shapes)).toEqual(idsOf(chart.shapes))
  })
})

describe('line operations', () => {
  const chart = parseChart(WRITTEN)
  const join: Omit<Line, 'id'> = {
    from: { shape: 'c9d0e1f2', side: 'bottom' },
    to: { shape: 'a1b2c3d4', side: 'bottom' },
    kind: 'straight',
    arrows: 'none',
    text: '',
    style: {},
  }

  it('inserts a line with a fresh id at the end', () => {
    const inserted = insertLine(chart, join)
    expect(inserted.lines).toHaveLength(3)
    expect(inserted.lines[2]).toEqual({ id: expect.stringMatching(/^[0-9a-f]{8}$/), ...join })
  })

  it('replaces and removes lines by id', () => {
    const updated = updateLines(chart, [{ ...chart.lines[0], arrows: 'both' }])
    expect(updated.lines.map((line) => line.arrows)).toEqual(['both', 'both'])
    expect(updated.lines[1]).toBe(chart.lines[1])
    expect(idsOf(removeLines(chart, ['0a1b2c3d']).lines)).toEqual(['4e5f6a7b'])
    expect(removeLines(chart, ['0a1b2c3d']).shapes).toBe(chart.shapes)
  })
})
