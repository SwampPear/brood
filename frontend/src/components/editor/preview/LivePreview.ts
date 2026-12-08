import type * as Monaco from 'monaco-editor'
import { rangeOf } from '../Commands'
import { serializeTable, type TableData } from '../table/Table'
import { TableWidget } from '../table/TableWidget'
import { renderInline } from './Inline'
import { renderMath } from './Math'
import { revealed, scan, type Span, type Table, type Task } from './Scan'

type Editor = Monaco.editor.IStandaloneCodeEditor

type Foldable = Editor & {
  setHiddenAreas?: (ranges: Monaco.IRange[], source?: unknown) => void
}

const GLYPHS = /md-(bullet|task)/

const HIDDEN = {
  inlineClassName: 'md-hidden',
  inlineClassNameAffectsLetterSpacing: true,
} as const

export class LivePreview {
  private decorations: Monaco.editor.IEditorDecorationsCollection
  private zones = new Map<string, Zone>()
  private folded = ''
  private pending: Span | null = null
  private boxes: Task[] = []
  private disposables: Monaco.IDisposable[] = []
  private enabled = false
  private focused = false

  constructor(
    private readonly editor: Editor,
    private readonly monaco: typeof Monaco,
  ) {
    this.decorations = editor.createDecorationsCollection([])
    this.disposables.push(
      editor.onDidChangeModelContent(() => this.refresh()),
      editor.onDidChangeCursorSelection(() => this.refresh()),
      editor.onDidChangeModel(() => this.refresh()),
      editor.onDidFocusEditorText(() => {
        this.focused = true
        this.refresh()
      }),
      editor.onDidBlurEditorText(() => {
        this.focused = false
        this.refresh()
      }),
      editor.onMouseDown((event) => this.onMouseDown(event)),
      editor.onKeyDown((event) => this.onKeyDown(event)),
    )
    this.focused = editor.hasTextFocus()
  }

  setEnabled(enabled: boolean): void {
    this.enabled = enabled
    this.refresh()
  }

  refresh(): void {
    const model = this.editor.getModel()
    if (!model) return
    if (!this.enabled || model.getLanguageId() !== 'markdown') return this.clear()

    const text = model.getValue()
    const cursors: Span[] = this.focused
      ? (this.editor.getSelections() ?? []).map((selection) => ({
          from: model.getOffsetAt(selection.getStartPosition()),
          to: model.getOffsetAt(selection.getEndPosition()),
        }))
      : []
    if (this.pending) cursors.push(this.pending)

    const found = scan(text)
    const decorations: Monaco.editor.IModelDeltaDecoration[] = []

    for (const marker of found.markers) {
      if (revealed(marker.owner, cursors, marker.inline)) continue
      decorations.push({ range: rangeOf(model, marker.from, marker.to), options: HIDDEN })
    }
    for (const style of found.styled) {
      decorations.push({
        range: rangeOf(model, style.from, style.to),
        options: {
          inlineClassName: style.className,
          inlineClassNameAffectsLetterSpacing: GLYPHS.test(style.className),
        },
      })
    }

    const drawn = found.blocks.filter((block) => !revealed(block, cursors))
    const folded: Monaco.IRange[] = drawn.map((block) => rangeOf(model, block.from, block.to))

    for (const fence of found.fences) {
      if (revealed(fence.owner, cursors)) continue
      for (const line of [fence.open, fence.close]) if (line) folded.push(rangeOf(model, line.from, line.to))
    }

    const tables = found.tables.filter((table) => !revealed(table, cursors))
    for (const table of tables) folded.push(rangeOf(model, table.from, table.to))

    if (coversEveryLine(folded, model.getLineCount())) {
      const index = folded.findIndex((range) => range.startLineNumber === 1)
      const range = folded[index]
      if (range) {
        if (range.endLineNumber === 1) folded.splice(index, 1)
        else folded[index] = { ...range, startLineNumber: 2, startColumn: 1 }
        decorations.push({
          range: {
            startLineNumber: 1,
            startColumn: 1,
            endLineNumber: 1,
            endColumn: model.getLineMaxColumn(1),
          },
          options: HIDDEN,
        })
      }
    }

    this.boxes = found.tasks
    this.decorations.set(decorations)
    this.fold(folded)
    this.draw(model, text, drawn, tables)
  }

  private onMouseDown(event: Monaco.editor.IEditorMouseEvent): void {
    const model = this.editor.getModel()
    const position = event.target.position
    if (!model || !position || !this.enabled) return
    if (model.getLanguageId() !== 'markdown') return

    const at = model.getOffsetAt(position)
    const hit = this.boxes.find((one) => at >= one.box.from && at <= one.box.to)
    if (!hit) return

    event.event.preventDefault()
    event.event.stopPropagation()
    this.editor.executeEdits('broodmother', [
      {
        range: rangeOf(model, hit.state.from, hit.state.to),
        text: hit.done ? ' ' : 'x',
      },
    ])
  }

  private onKeyDown(event: Monaco.IKeyboardEvent): void {
    const model = this.editor.getModel()
    const position = this.editor.getPosition()
    if (!model || !position || !this.enabled) return
    if (event.browserEvent.key !== 'ArrowDown' && event.browserEvent.key !== 'ArrowUp') return

    const down = event.browserEvent.key === 'ArrowDown'
    const line = position.lineNumber + (down ? 1 : -1)
    if (line < 1 || line > model.getLineCount()) return
    const at = model.getOffsetAt({ lineNumber: line, column: 1 })
    for (const zone of this.zones.values()) {
      if (zone.piece.kind !== 'table' || !zone.widget) continue
      const { from, to } = zone.piece.table
      if (at < from || at > to) continue
      event.preventDefault()
      event.stopPropagation()
      zone.widget.focusCell(down ? -1 : zone.piece.table.rows.length - 1, 0)
      return
    }
  }

  private fold(ranges: Monaco.IRange[]): void {
    const editor = this.editor as Foldable
    if (typeof editor.setHiddenAreas !== 'function') return
    const key = ranges
      .map((r) => `${r.startLineNumber}-${r.endLineNumber}`)
      .sort()
      .join(',')
    if (key === this.folded) return
    this.folded = key
    editor.setHiddenAreas(ranges)
  }

  private draw(model: Monaco.editor.ITextModel, text: string, blocks: { from: number; to: number; latex: string }[], tables: Table[]): void {
    const wanted = new Map<string, Piece>()
    for (const block of blocks) {
      const line = model.getPositionAt(block.to).lineNumber
      wanted.set(`math:${line}:${block.latex}`, {
        kind: 'math',
        key: block.latex,
        line,
        from: block.from,
        latex: block.latex,
      })
    }
    for (const table of tables) {
      const line = model.getPositionAt(table.to).lineNumber
      wanted.set(`table:${table.from}`, {
        kind: 'table',
        key: text.slice(table.from, table.to),
        line,
        from: table.from,
        table,
      })
    }

    const stale: string[] = []
    const moved: string[] = []
    for (const [identity, zone] of this.zones) {
      const piece = wanted.get(identity)
      if (!piece) {
        stale.push(identity)
        continue
      }
      const changed = piece.key !== zone.piece.key || piece.line !== zone.piece.line
      zone.piece = piece
      if (!changed) continue
      if (piece.kind === 'table' && zone.widget) {
        zone.widget.update(piece.table)
        zone.descriptor.afterLineNumber = piece.line
        zone.descriptor.heightInPx = zone.widget.height || zone.descriptor.heightInPx
        moved.push(identity)
      }
    }

    const additions: { identity: string; piece: Piece }[] = []
    for (const [identity, piece] of wanted) if (!this.zones.has(identity)) additions.push({ identity, piece })
    if (!stale.length && !moved.length && !additions.length) return

    const width = this.editor.getLayoutInfo().contentWidth
    const stage = this.editor.getDomNode() ?? document.body
    const built = additions.map(({ identity, piece }) => {
      const made = this.build(identity, piece)
      return { identity, piece, ...made, height: measure(made.host, width, stage) }
    })

    this.editor.changeViewZones((accessor) => {
      for (const identity of stale) {
        const zone = this.zones.get(identity)
        if (!zone) continue
        zone.widget?.dispose()
        accessor.removeZone(zone.id)
        this.zones.delete(identity)
      }
      for (const identity of moved) {
        const zone = this.zones.get(identity)
        if (zone) accessor.layoutZone(zone.id)
      }
      for (const one of built) {
        const descriptor: Monaco.editor.IViewZone = {
          afterLineNumber: one.piece.line,
          domNode: one.host,
          heightInPx: one.height,
          suppressMouseDown: true,
          showInHiddenAreas: true,
        }
        this.zones.set(one.identity, {
          id: accessor.addZone(descriptor),
          piece: one.piece,
          host: one.host,
          widget: one.widget,
          descriptor,
        })
      }
    })
  }

  private build(identity: string, piece: Piece): { host: HTMLElement; widget: TableWidget | null } {
    if (piece.kind === 'math') {
      const host = document.createElement('div')
      host.className = 'md-math-zone'
      host.appendChild(renderMath(piece.latex, true))
      host.addEventListener('mousedown', (event) => {
        event.preventDefault()
        event.stopPropagation()
        this.reveal(identity)
      })
      return { host, widget: null }
    }
    const widget = new TableWidget({
      table: piece.table,
      render: renderInline,
      apply: (next) => this.applyTable(identity, next),
      remove: () => this.removeTable(identity),
      revealSource: () => this.reveal(identity),
      exit: (edge) => this.exitTable(identity, edge),
      relayout: () => this.layout(identity),
    })
    return { host: widget.host, widget }
  }

  private applyTable(identity: string, next: TableData): void {
    const model = this.editor.getModel()
    const zone = this.zones.get(identity)
    if (!model || !zone || zone.piece.kind !== 'table') return
    const { from, to } = zone.piece.table
    this.editor.executeEdits('broodmother', [{ range: rangeOf(model, from, to), text: serializeTable(next) }])
  }

  private removeTable(identity: string): void {
    const model = this.editor.getModel()
    const zone = this.zones.get(identity)
    if (!model || !zone || zone.piece.kind !== 'table') return
    const { from, to } = zone.piece.table
    const end = Math.min(model.getValue().length, to + 1)
    this.editor.executeEdits('broodmother', [{ range: rangeOf(model, from, end), text: '' }])
  }

  private reveal(identity: string): void {
    const model = this.editor.getModel()
    const zone = this.zones.get(identity)
    if (!model || !zone) return
    const caret = zone.piece.from + (zone.piece.kind === 'math' ? 2 : 0)
    this.focused = true
    this.pending = { from: zone.piece.from, to: caret }
    this.refresh()
    this.editor.setPosition(model.getPositionAt(caret))
    this.editor.focus()
    this.pending = null
  }

  private exitTable(identity: string, edge: 'above' | 'below'): void {
    const model = this.editor.getModel()
    const zone = this.zones.get(identity)
    if (!model || !zone || zone.piece.kind !== 'table') return
    const line =
      edge === 'above' ? model.getPositionAt(zone.piece.table.from).lineNumber - 1 : model.getPositionAt(zone.piece.table.to).lineNumber + 1
    if (line < 1 || line > model.getLineCount()) return
    const column = edge === 'above' ? model.getLineMaxColumn(line) : 1
    this.editor.setPosition({ lineNumber: line, column })
    this.editor.focus()
  }

  private layout(identity: string): void {
    const zone = this.zones.get(identity)
    const height = zone?.widget?.height
    if (!zone || !height || height === zone.descriptor.heightInPx) return
    zone.descriptor.heightInPx = height
    this.editor.changeViewZones((accessor) => accessor.layoutZone(zone.id))
  }

  private clear(): void {
    this.decorations.set([])
    this.fold([])
    if (!this.zones.size) return
    this.editor.changeViewZones((accessor) => {
      for (const zone of this.zones.values()) {
        zone.widget?.dispose()
        accessor.removeZone(zone.id)
      }
    })
    this.zones.clear()
  }

  dispose(): void {
    this.clear()
    for (const one of this.disposables) one.dispose()
    this.disposables = []
  }
}

type Piece =
  | { kind: 'math'; key: string; line: number; from: number; latex: string }
  | { kind: 'table'; key: string; line: number; from: number; table: Table }

interface Zone {
  id: string
  piece: Piece
  host: HTMLElement
  widget: TableWidget | null
  descriptor: Monaco.editor.IViewZone
}

function coversEveryLine(ranges: Monaco.IRange[], lines: number): boolean {
  const covered = new Set<number>()
  for (const range of ranges) for (let line = range.startLineNumber; line <= range.endLineNumber; line++) covered.add(line)
  return covered.size >= lines
}

function measure(host: HTMLElement, width: number, within: HTMLElement): number {
  const stage = document.createElement('div')
  stage.style.cssText = `position:absolute;visibility:hidden;pointer-events:none;left:-9999px;top:0;width:${width}px`
  stage.appendChild(host)
  within.appendChild(stage)
  const height = host.getBoundingClientRect().height
  within.removeChild(stage)
  stage.removeChild(host)
  return Math.max(1, Math.ceil(height))
}
