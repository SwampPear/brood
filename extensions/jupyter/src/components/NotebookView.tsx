import { useMemo, useState } from 'react'
import type { CellType, Notebook, NotebookCell as Cell } from '@/types/Notebook'
import type { Theme } from '@/types/Theme'
import { insertCell, languageOf, moveCell, parseNotebook, removeCell, serializeNotebook, setCellSource, setCellType } from '@/utils/Notebook'
import { Editor } from './Editor'
import { Icon } from './Icon'
import { NotebookCell } from './NotebookCell'

interface NotebookViewProps {
  text: string
  onChange: (text: string) => void
  theme: Theme
  fileImageUrl: (link: string) => Promise<string>
}

type Parsed = { notebook: Notebook; failure: null } | { notebook: null; failure: string }

function parse(text: string): Parsed {
  try {
    return { notebook: parseNotebook(text), failure: null }
  } catch (error) {
    return { notebook: null, failure: `${(error as Error).message} It opens as text.` }
  }
}

// A cell keeps its key across writes from disk, so an agent's write does not take the caret out of the cell being edited.
const keyOf = (cell: Cell, index: number) => cell.id ?? `at ${index}`

export function NotebookView({ text, onChange, theme, fileImageUrl }: NotebookViewProps) {
  const parsed = useMemo(() => parse(text), [text])
  const [focusedKey, setFocusedKey] = useState<string | null>(null)

  if (parsed.notebook === null) {
    return (
      <div className="notebook-as-text">
        <p className="failure" role="alert">
          {parsed.failure}
        </p>
        <Editor text={text} onChange={onChange} language="json" theme={theme} />
      </div>
    )
  }

  const notebook = parsed.notebook
  const language = languageOf(notebook)
  const save = (next: Notebook) => onChange(serializeNotebook(next))

  function add(at: number, type: CellType) {
    const next = insertCell(notebook, at, type)
    setFocusedKey(keyOf(next.cells[at], at))
    save(next)
  }

  function move(index: number, to: number) {
    const next = moveCell(notebook, index, to)
    if (next === notebook) return
    if (focusedKey === keyOf(notebook.cells[index], index)) setFocusedKey(keyOf(next.cells[to], to))
    save(next)
  }

  return (
    <div className="notebook">
      <div className="notebook-cells">
        {notebook.cells.map((cell, index) => {
          const key = keyOf(cell, index)
          return (
            <NotebookCell
              key={key}
              cell={cell}
              number={index + 1}
              isFirst={index === 0}
              isLast={index === notebook.cells.length - 1}
              language={language}
              theme={theme}
              fileImageUrl={fileImageUrl}
              focused={focusedKey === key}
              actions={{
                focus: () => setFocusedKey(key),
                leave: () => setFocusedKey(null),
                changeSource: (source) => save(setCellSource(notebook, index, source)),
                insertBelow: () => add(index + 1, 'code'),
                remove: () => {
                  if (focusedKey === key) setFocusedKey(null)
                  save(removeCell(notebook, index))
                },
                moveUp: () => move(index, index - 1),
                moveDown: () => move(index, index + 1),
                toggleType: () => save(setCellType(notebook, index, cell.cell_type === 'code' ? 'markdown' : 'code')),
              }}
            />
          )
        })}
        <div className="add-cells">
          <AddCell label="Add code cell" onClick={() => add(notebook.cells.length, 'code')}>
            Code
          </AddCell>
          <AddCell label="Add markdown cell" onClick={() => add(notebook.cells.length, 'markdown')}>
            Markdown
          </AddCell>
        </div>
      </div>
    </div>
  )
}

function AddCell({ label, onClick, children }: { label: string; onClick: () => void; children: string }) {
  return (
    <button type="button" aria-label={label} onClick={onClick} className="add-cell">
      <Icon name="plus" size={12} />
      {children}
    </button>
  )
}
