import { type ReactNode, useEffect, useState } from 'react'
import type { CellAttachments, NotebookCell as Cell } from '@/types/Notebook'
import type { Theme } from '@/types/Theme'
import { cx } from '@/utils/Cx'
import { highlightToHtml } from '@/utils/Highlighter'
import { textOf } from '@/utils/Notebook'
import { CellOutput } from './CellOutput'
import { Editor } from './Editor'
import { Icon } from './Icon'
import { RenderedMarkdown } from './RenderedMarkdown'

const NO_ATTACHMENTS: CellAttachments = {}

function Tool({ label, onClick, disabled = false, children }: { label: string; onClick: () => void; disabled?: boolean; children: ReactNode }) {
  return (
    <button type="button" className="cell-tool" aria-label={label} title={label} onClick={onClick} disabled={disabled}>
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
  theme: Theme
  fileImageUrl: (link: string) => Promise<string>
  focused: boolean
  actions: CellActions
}

const languageOfCell = (cell: Cell, codeLanguage: string) =>
  cell.cell_type === 'code' ? codeLanguage : cell.cell_type === 'markdown' ? 'markdown' : 'plaintext'

export function NotebookCell({ cell, number, isFirst, isLast, language, theme, fileImageUrl, focused, actions }: NotebookCellProps) {
  const source = textOf(cell.source)
  const cellLanguage = languageOfCell(cell, language)
  const isCode = cell.cell_type === 'code'

  return (
    <section
      aria-label={`Cell ${number}`}
      className="cell"
      onBlur={(event) => {
        // Leaving the window is not leaving the cell.
        if (focused && document.hasFocus() && !event.currentTarget.contains(event.relatedTarget)) actions.leave()
      }}
    >
      <div className="cell-count">{isCode && `[${cell.execution_count ?? ' '}]`}</div>
      <div className={cx('cell-body', focused && 'cell-body-focused')}>
        <div className={cx('cell-source', isCode && 'cell-source-code')}>
          {focused ? (
            <Editor text={source} onChange={actions.changeSource} language={cellLanguage} theme={theme} cell />
          ) : cell.cell_type === 'markdown' && source !== '' ? (
            <RenderedMarkdown source={source} attachments={cell.attachments ?? NO_ATTACHMENTS} fileImageUrl={fileImageUrl} onFocus={actions.focus} />
          ) : (
            <StaticSource source={source} language={cellLanguage} theme={theme} onFocus={actions.focus} />
          )}
        </div>
        {cell.outputs && cell.outputs.length > 0 && (
          <section className="cell-outputs" aria-label="Outputs">
            {cell.outputs.map((output, index) => (
              <CellOutput key={index} output={output} />
            ))}
          </section>
        )}
      </div>
      <div className="cell-tools">
        <Tool label={isCode ? 'Turn into markdown' : 'Turn into code'} onClick={actions.toggleType}>
          <span className="cell-tool-letters">{isCode ? 'M↓' : '{ }'}</span>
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
function StaticSource({ source, language, theme, onFocus }: { source: string; language: string; theme: Theme; onFocus: () => void }) {
  const [html, setHtml] = useState<string | null>(null)

  useEffect(() => {
    let current = true
    void highlightToHtml(source, language, theme).then((highlighted) => current && setHtml(highlighted))
    return () => {
      current = false
    }
  }, [source, language, theme])

  return (
    <div tabIndex={0} onFocus={onFocus} className="notebook-source">
      {source === '' ? (
        <span className="notebook-source-empty">Empty cell</span>
      ) : html === null ? (
        <pre>{source}</pre>
      ) : (
        <div dangerouslySetInnerHTML={{ __html: html }} />
      )}
    </div>
  )
}
