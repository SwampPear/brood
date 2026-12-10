import type { CellType, MultilineText, Notebook, NotebookCell } from '@/types/Notebook'

const EMPTY_NOTEBOOK: Notebook = { cells: [], metadata: {}, nbformat: 4, nbformat_minor: 5 }

const isRecord = (value: unknown): value is Record<string, unknown> => typeof value === 'object' && value !== null && !Array.isArray(value)

export function parseNotebook(text: string): Notebook {
  if (text.trim() === '') return structuredClone(EMPTY_NOTEBOOK)
  let parsed: unknown
  try {
    parsed = JSON.parse(text)
  } catch (error) {
    throw new Error(`This notebook is not valid JSON: ${(error as Error).message}`)
  }
  if (!isRecord(parsed) || !Array.isArray(parsed.cells)) throw new Error('This notebook has no list of cells.')
  if (parsed.nbformat !== 4) throw new Error(`This notebook is nbformat ${String(parsed.nbformat)}; only nbformat 4 opens as cells.`)
  if (!parsed.cells.every((cell) => isRecord(cell) && typeof cell.cell_type === 'string')) throw new Error('This notebook has a cell with no type.')
  return parsed as Notebook
}

// The way Jupyter writes a notebook: one-space indent, sorted keys, non-ASCII as written, and a trailing newline.
export function serializeNotebook(notebook: Notebook): string {
  return `${JSON.stringify(sortedKeys(notebook), null, 1)}\n`
}

function sortedKeys(value: unknown): unknown {
  if (Array.isArray(value)) return value.map(sortedKeys)
  if (!isRecord(value)) return value
  return Object.fromEntries(
    Object.keys(value)
      .sort()
      .map((key) => [key, sortedKeys(value[key])]),
  )
}

export const textOf = (text: MultilineText | undefined): string => (Array.isArray(text) ? text.join('') : (text ?? ''))

export const linesOf = (text: string): string[] => text.match(/[^\n]*\n|[^\n]+$/g) ?? []

// nbformat 4.5 gave cells ids; an older notebook must not gain them.
const hasCellIds = (notebook: Notebook) => notebook.nbformat_minor >= 5

const newCellId = () => crypto.randomUUID().replaceAll('-', '').slice(0, 8)

function newCell(notebook: Notebook, type: CellType): NotebookCell {
  const cell: NotebookCell = { cell_type: type, metadata: {}, source: [] }
  if (hasCellIds(notebook)) cell.id = newCellId()
  return type === 'code' ? { ...cell, execution_count: null, outputs: [] } : cell
}

const withCells = (notebook: Notebook, cells: NotebookCell[]): Notebook => ({ ...notebook, cells })

export function insertCell(notebook: Notebook, index: number, type: CellType): Notebook {
  const cells = [...notebook.cells]
  cells.splice(index, 0, newCell(notebook, type))
  return withCells(notebook, cells)
}

export function removeCell(notebook: Notebook, index: number): Notebook {
  return withCells(
    notebook,
    notebook.cells.filter((_, at) => at !== index),
  )
}

export function moveCell(notebook: Notebook, from: number, to: number): Notebook {
  if (to < 0 || to >= notebook.cells.length) return notebook
  const cells = [...notebook.cells]
  const [moved] = cells.splice(from, 1)
  cells.splice(to, 0, moved)
  return withCells(notebook, cells)
}

function replaceCell(notebook: Notebook, index: number, cell: NotebookCell): Notebook {
  return withCells(
    notebook,
    notebook.cells.map((one, at) => (at === index ? cell : one)),
  )
}

export function setCellSource(notebook: Notebook, index: number, source: string): Notebook {
  return replaceCell(notebook, index, { ...notebook.cells[index], source: linesOf(source) })
}

// Only a code cell holds outputs and an execution count, and only a markdown or raw cell holds attachments.
export function setCellType(notebook: Notebook, index: number, type: CellType): Notebook {
  const { outputs, execution_count, attachments, ...rest } = notebook.cells[index]
  if (rest.cell_type === type) return notebook
  const cell: NotebookCell =
    type === 'code'
      ? { ...rest, cell_type: type, execution_count: null, outputs: [] }
      : { ...rest, ...(attachments && { attachments }), cell_type: type }
  return replaceCell(notebook, index, cell)
}

export const languageOf = (notebook: Notebook): string => {
  const info = notebook.metadata.language_info
  return isRecord(info) && typeof info.name === 'string' ? info.name.toLowerCase() : 'python'
}
