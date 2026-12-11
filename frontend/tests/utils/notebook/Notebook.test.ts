import { readFileSync } from 'node:fs'
import { describe, expect, it } from 'vitest'
import {
  insertCell,
  languageOf,
  linesOf,
  moveCell,
  parseNotebook,
  removeCell,
  serializeNotebook,
  setCellSource,
  setCellType,
  textOf,
} from '@/utils/notebook/Notebook'

// Written by nbformat 5.10's own writer, as Jupyter saves.
const WRITTEN_BY_JUPYTER = readFileSync(new URL('./fixtures/jupyter.ipynb', import.meta.url), 'utf8')

describe('notebook format', () => {
  it('writes an unedited notebook back byte for byte', () => {
    expect(serializeNotebook(parseNotebook(WRITTEN_BY_JUPYTER))).toBe(WRITTEN_BY_JUPYTER)
  })

  it('reads an empty file as an empty notebook', () => {
    expect(parseNotebook('').cells).toEqual([])
    expect(parseNotebook('  \n').nbformat).toBe(4)
  })

  it('refuses broken JSON, other nbformats and cells with no type, saying why', () => {
    expect(() => parseNotebook('{"cells": [')).toThrow(/not valid JSON/)
    expect(() => parseNotebook('{"nbformat": 3, "cells": []}')).toThrow('This notebook is nbformat 3; only nbformat 4 opens as cells.')
    expect(() => parseNotebook('{"nbformat": 4}')).toThrow('This notebook has no list of cells.')
    expect(() => parseNotebook('{"nbformat": 4, "cells": [{}]}')).toThrow('This notebook has a cell with no type.')
  })

  it('keeps fields it does not know', () => {
    const notebook = parseNotebook('{"cells": [], "metadata": {"z": 1, "a": {"b": [2]}}, "nbformat": 4, "nbformat_minor": 5, "extra": true}')
    expect(serializeNotebook(notebook)).toContain('"extra": true')
    expect(serializeNotebook(notebook)).toContain('"a": {\n   "b": [\n    2\n   ]\n  },\n  "z": 1')
  })

  it('splits text into lines that keep their newlines, and joins them back', () => {
    expect(linesOf('a\nb\n\nc')).toEqual(['a\n', 'b\n', '\n', 'c'])
    expect(linesOf('a\n')).toEqual(['a\n'])
    expect(linesOf('')).toEqual([])
    expect(textOf(['a\n', 'b'])).toBe('a\nb')
    expect(textOf('as one')).toBe('as one')
    expect(textOf(undefined)).toBe('')
  })

  it('takes its code language from the notebook, or Python', () => {
    expect(languageOf(parseNotebook(WRITTEN_BY_JUPYTER))).toBe('python')
    expect(languageOf(parseNotebook('{"cells": [], "metadata": {"language_info": {"name": "R"}}, "nbformat": 4}'))).toBe('r')
    expect(languageOf(parseNotebook(''))).toBe('python')
  })
})

describe('cell operations', () => {
  const notebook = parseNotebook(WRITTEN_BY_JUPYTER)

  it('inserts a code cell with no outputs, and an id only from nbformat 4.5', () => {
    const inserted = insertCell(notebook, 1, 'code').cells[1]
    expect(inserted).toMatchObject({ cell_type: 'code', source: [], metadata: {}, outputs: [], execution_count: null })
    expect(inserted.id).toMatch(/^[0-9a-f]{8}$/)

    const older = insertCell({ ...notebook, nbformat_minor: 4 }, 0, 'markdown').cells[0]
    expect(older).toEqual({ cell_type: 'markdown', source: [], metadata: {} })
  })

  it('removes and moves cells, and does not move one past either end', () => {
    expect(removeCell(notebook, 0).cells.map((cell) => cell.id)).toEqual(notebook.cells.slice(1).map((cell) => cell.id))
    const ids = notebook.cells.map((cell) => cell.id)
    expect(moveCell(notebook, 0, 1).cells.map((cell) => cell.id)).toEqual([ids[1], ids[0], ...ids.slice(2)])
    expect(moveCell(notebook, 0, -1)).toBe(notebook)
    expect(moveCell(notebook, ids.length - 1, ids.length)).toBe(notebook)
  })

  it('sets a cell source as lines, keeping its outputs', () => {
    const edited = setCellSource(notebook, 1, 'print(1)\nprint(2)')
    expect(edited.cells[1].source).toEqual(['print(1)\n', 'print(2)'])
    expect(edited.cells[1].outputs).toEqual(notebook.cells[1].outputs)
    expect(edited.cells[0]).toBe(notebook.cells[0])
  })

  it('drops outputs when a code cell turns to markdown, and starts them empty the other way', () => {
    const markdown = setCellType(notebook, 1, 'markdown').cells[1]
    expect(markdown.cell_type).toBe('markdown')
    expect(markdown).not.toHaveProperty('outputs')
    expect(markdown).not.toHaveProperty('execution_count')
    expect(markdown.source).toEqual(notebook.cells[1].source)

    const code = setCellType(notebook, 0, 'code').cells[0]
    expect(code).toMatchObject({ cell_type: 'code', outputs: [], execution_count: null })
    expect(setCellType(notebook, 1, 'code')).toBe(notebook)
  })

  it('drops attachments when a markdown cell turns to code, and keeps them for raw', () => {
    const attachments = { 'plot.png': { 'image/png': 'AAAA' } }
    const withImage = { ...notebook, cells: [{ ...notebook.cells[0], attachments }] }
    expect(setCellType(withImage, 0, 'code').cells[0]).not.toHaveProperty('attachments')
    expect(setCellType(withImage, 0, 'raw').cells[0].attachments).toEqual(attachments)
  })

  it('leaves every other cell as written after an edit', () => {
    const written = serializeNotebook(setCellSource(notebook, 4, 'new'))
    expect(written).toBe(WRITTEN_BY_JUPYTER.replace('"source": []\n  }\n ]', '"source": [\n    "new"\n   ]\n  }\n ]'))
  })
})
