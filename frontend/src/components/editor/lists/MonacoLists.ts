import type * as Monaco from 'monaco-editor'
import { continueList, hangingNewline, indent, outdent, renumber, type Edit, type Point, type Region } from './Lists'

type Editor = Monaco.editor.IStandaloneCodeEditor
type Model = Monaco.editor.ITextModel

export const IN_MARKDOWN = 'editorTextFocus && editorLangId == markdown'

const WHEN = `${IN_MARKDOWN} && !suggestWidgetVisible`

// isAdopting says the change came from disk rather than typing, and a list someone else wrote is left numbered as they wrote it.
// Keys are bound as actions rather than commands: a command's binding is shared by every editor on the page and outlives its own, an action's is this editor's and goes when it is disposed.
export function installLists(editor: Editor, monaco: typeof Monaco, isAdopting: () => boolean): Monaco.IDisposable[] {
  const { KeyCode, KeyMod } = monaco
  const key = (id: string, label: string, keybinding: number, run: () => void) =>
    editor.addAction({ id, label, keybindings: [keybinding], keybindingContext: WHEN, run })

  const keys = [
    key('brood.list.continue', 'Continue List', KeyCode.Enter, () => typing(editor, continueList)),
    key('brood.list.hangingNewline', 'New Line in List Item', KeyMod.Shift | KeyCode.Enter, () => typing(editor, hangingNewline)),
    key('brood.list.indent', 'Indent List Item', KeyCode.Tab, () => moving(editor, indent)),
    key('brood.list.outdent', 'Outdent List Item', KeyMod.Shift | KeyCode.Tab, () => moving(editor, outdent)),
  ]

  let counting = false
  editor.onDidChangeModelContent((event) => {
    const model = editor.getModel()
    if (counting || isAdopting() || !model || model.getLanguageId() !== 'markdown') return

    const touched: number[] = []
    for (const change of event.changes) {
      const first = change.range.startLineNumber - 1
      const last = first + (change.text.match(/\n/g) ?? []).length
      for (let line = first; line <= last + 1; line++) touched.push(line)
    }

    const edits = renumber(model.getLinesContent(), touched)
    if (!edits.length) return
    counting = true
    model.pushEditOperations(editor.getSelections(), edits.map(operation), () => null)
    counting = false
  })
  return keys
}

function typing(editor: Editor, run: (lines: string[], carets: Point[]) => Edit[] | null): void {
  const model = editor.getModel()
  const selections = editor.getSelections() ?? []
  const carets = selections.filter((one) => one.isEmpty()).map(pointOf)
  const edits = model && carets.length === selections.length ? run(model.getLinesContent(), carets) : null

  if (!edits || !model) return editor.trigger('keyboard', 'type', { text: '\n' })
  editor.executeEdits('broodmother', edits.map(operation))
  editor.pushUndoStop()
}

function moving(editor: Editor, run: (lines: string[], regions: Region[]) => Edit[]): void {
  const model = editor.getModel()
  const selections = editor.getSelections()
  if (!model || !selections) return
  const edits = run(model.getLinesContent(), selections.map(regionOf))
  if (!edits.length) return
  editor.executeEdits('broodmother', edits.map(operation))
  editor.pushUndoStop()
}

function pointOf(selection: Monaco.Selection): Point {
  return {
    line: selection.startLineNumber - 1,
    column: selection.startColumn - 1,
  }
}

function regionOf(selection: Monaco.Selection): Region {
  return {
    start: { line: selection.startLineNumber - 1, column: selection.startColumn - 1 },
    end: { line: selection.endLineNumber - 1, column: selection.endColumn - 1 },
  }
}

function operation(edit: Edit): Monaco.editor.IIdentifiedSingleEditOperation {
  return {
    range: {
      startLineNumber: edit.start.line + 1,
      startColumn: edit.start.column + 1,
      endLineNumber: edit.end.line + 1,
      endColumn: edit.end.column + 1,
    },
    text: edit.text,
    forceMoveMarkers: true,
  }
}
