'use client'

import { type ReactNode, useEffect, useState } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { Editor } from '@/components/editor/Editor'
import { highlightToHtml } from '@/components/editor/monaco/Highlighter'
import type { CellAttachments, NotebookCell as Cell } from '@/types/Notebook'
import { cx } from '@/utils/core/Cx'
import { textOf } from '@/utils/notebook/Notebook'
import { CellOutput } from './CellOutput'
import { RenderedMarkdown } from './RenderedMarkdown'

const NO_ATTACHMENTS: CellAttachments = {}

const TOOL =
  'grid size-6 cursor-pointer place-items-center rounded-sm text-ink/45 hover:bg-ink/6 hover:text-ink/80 disabled:cursor-default disabled:opacity-30'

function Tool({ label, onClick, disabled = false, children }: { label: string; onClick: () => void; disabled?: boolean; children: ReactNode }) {
  return (
    <button type="button" className={TOOL} aria-label={label} title={label} onClick={onClick} disabled={disabled}>
      {children}
    </button>
  )
}

export interface CellActions {
  focus: () => void
  leave: () => void
  changeSource: (source: string) => void
  insertBelow: () => void
  remove: () => void
  moveUp: () => void
  moveDown: () => void
  toggleType: () => void
}

interface NotebookCellProps {
  cell: Cell
  number: number
  isFirst: boolean
  isLast: boolean
  language: string
  path: string
  themeId: string
  fileImageUrl: (link: string) => string
  focused: boolean
  actions: CellActions
}

const languageOfCell = (cell: Cell, codeLanguage: string) =>
  cell.cell_type === 'code' ? codeLanguage : cell.cell_type === 'markdown' ? 'markdown' : 'plaintext'

export function NotebookCell({ cell, number, isFirst, isLast, language, path, themeId, fileImageUrl, focused, actions }: NotebookCellProps) {
  const source = textOf(cell.source)
  const cellLanguage = languageOfCell(cell, language)
  const isCode = cell.cell_type === 'code'

  return (
    <section
      aria-label={`Cell ${number}`}
      className="group relative flex"
      onBlur={(event) => {
        // Leaving the window is not leaving the cell.
        if (focused && document.hasFocus() && !event.currentTarget.contains(event.relatedTarget)) actions.leave()
      }}
    >
      <div className="w-12 shrink-0 pt-2.5 pr-2 text-right font-mono text-[11px] text-ink/35 select-none">
        {isCode && `[${cell.execution_count ?? ' '}]`}
      </div>
      <div
        className={cx(
          'min-w-0 flex-1 border-l-2 pl-1 transition-colors',
          focused ? 'border-opal-indigo/70' : 'border-transparent group-hover:border-sand-400',
        )}
      >
        <div className={cx('rounded-sm', isCode && 'border border-sand-300/80')}>
          {focused ? (
            <Editor text={source} onChange={actions.changeSource} path={path} themeId={themeId} language={cellLanguage} cell />
          ) : cell.cell_type === 'markdown' && source !== '' ? (
            <RenderedMarkdown source={source} attachments={cell.attachments ?? NO_ATTACHMENTS} fileImageUrl={fileImageUrl} onFocus={actions.focus} />
          ) : (
            <StaticSource source={source} language={cellLanguage} themeId={themeId} onFocus={actions.focus} />
          )}
        </div>
        {cell.outputs && cell.outputs.length > 0 && (
          <section className="flex flex-col gap-1 py-1" aria-label="Outputs">
            {cell.outputs.map((output, index) => (
              <CellOutput key={index} output={output} />
            ))}
          </section>
        )}
      </div>
      <div className="absolute -top-3 right-2 z-10 flex items-center rounded-md border border-sand-300 bg-sand-50 px-0.5 opacity-0 shadow-sm transition-opacity group-focus-within:opacity-100 group-hover:opacity-100">
        <Tool label={isCode ? 'Turn into markdown' : 'Turn into code'} onClick={actions.toggleType}>
          <span className="font-mono text-[10px] leading-none">{isCode ? 'M↓' : '{ }'}</span>
        </Tool>
        <Tool label="Move cell up" onClick={actions.moveUp} disabled={isFirst}>
          <Icon name="chevron-up" size={14} />
        </Tool>
        <Tool label="Move cell down" onClick={actions.moveDown} disabled={isLast}>
          <Icon name="chevron-down" size={14} />
        </Tool>
        <Tool label="Add cell below" onClick={actions.insertBelow}>
          <Icon name="plus" size={14} />
        </Tool>
        <Tool label="Delete cell" onClick={actions.remove}>
          <Icon name="trash" size={14} />
        </Tool>
      </div>
    </section>
  )
}

// The source highlighted without an editor, so a long notebook holds one Monaco at a time.
function StaticSource({ source, language, themeId, onFocus }: { source: string; language: string; themeId: string; onFocus: () => void }) {
  const [html, setHtml] = useState<string | null>(null)

  useEffect(() => {
    let current = true
    void highlightToHtml(source, language, themeId).then((highlighted) => current && setHtml(highlighted))
    return () => {
      current = false
    }
  }, [source, language, themeId])

  return (
    <div tabIndex={0} onFocus={onFocus} className="notebook-source cursor-text px-3 py-2 font-mono text-[13px] leading-[19px] focus:outline-none">
      {source === '' ? (
        <span className="text-ink-faint">Empty cell</span>
      ) : html === null ? (
        <pre className="m-0 whitespace-pre-wrap">{source}</pre>
      ) : (
        <div dangerouslySetInnerHTML={{ __html: html }} />
      )}
    </div>
  )
}
