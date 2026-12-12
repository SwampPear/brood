'use client'

import './Notebook.css'
import { useMemo, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { Icon } from '@/components/core/icon/Icon'
import { Failure } from '@/components/core/form/Failure'
import { Editor } from '@/components/editor/Editor'
import type { DocRoot } from '@/types/Doc'
import type { CellType, Notebook, NotebookCell as Cell } from '@/types/Notebook'
import { insertCell, languageOf, moveCell, parseNotebook, removeCell, serializeNotebook, setCellSource, setCellType } from '@/utils/notebook/Notebook'
import { resolveFrom } from '@/utils/core/Path'
import { NotebookCell } from './NotebookCell'

interface NotebookViewProps {
  project: string
  root: DocRoot
  text: string
  onChange: (text: string) => void
  path: string
  themeId: string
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

export function NotebookView({ project, root, text, onChange, path, themeId }: NotebookViewProps) {
  const parsed = useMemo(() => parse(text), [text])
  const [focusedKey, setFocusedKey] = useState<string | null>(null)

  if (parsed.notebook === null) {
    return (
      <>
        <Failure message={parsed.failure} className="px-3 py-1 text-xs" />
        <div className="min-h-0 flex-1">
          <Editor text={text} onChange={onChange} path={path} themeId={themeId} />
        </div>
      </>
    )
  }

  const notebook = parsed.notebook
  const fileImageUrl = (link: string) => {
    const linked = resolveFrom(path, link)
    return linked === null ? link : broodApi.imageUrl(project, root, linked)
  }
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
    <div className="min-h-0 flex-1 overflow-y-auto">
      <div className="mx-auto flex max-w-4xl flex-col gap-5 py-8 pr-6">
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
              fileImageUrl={fileImageUrl}
              path={path}
              themeId={themeId}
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
        <div className="flex gap-1 pl-12 text-xs text-ink/45">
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
    <button
      type="button"
      aria-label={label}
      onClick={onClick}
      className="flex cursor-pointer items-center gap-1 rounded-sm px-2 py-1 hover:bg-ink/6 hover:text-ink/80"
    >
      <Icon name="plus" size={12} />
      {children}
    </button>
  )
}
