import type * as Monaco from 'monaco-editor'
import { INDENT } from '../lists/Lists'

export const SHARED: Monaco.editor.IStandaloneEditorConstructionOptions = {
  automaticLayout: true,
  wordWrap: 'on',
  smoothScrolling: true,
  cursorBlinking: 'smooth',
  scrollBeyondLastLine: false,
  tabSize: 2,
  // Monaco draws its own scrollbars, which the app's scrollbar-width rule cannot reach.
  scrollbar: {
    vertical: 'hidden',
    horizontal: 'hidden',
    useShadows: false,
  },
}

export const CODE: Monaco.editor.IStandaloneEditorConstructionOptions = {
  ...SHARED,
  minimap: { enabled: true },
  lineNumbers: 'on',
  folding: true,
  renderWhitespace: 'selection',
  bracketPairColorization: { enabled: true },
  fontLigatures: true,
  padding: { top: 32, bottom: 96 },
  rulers: [80, 100],
}

// A note is prose, so it gets none of a code editor's furniture: no line numbers, minimap, rulers or guides, and the app's own face.
export const PROSE: Monaco.editor.IStandaloneEditorConstructionOptions = {
  ...SHARED,
  minimap: { enabled: false },
  lineNumbers: 'off',
  folding: false,
  glyphMargin: false,
  lineDecorationsWidth: 0,
  lineNumbersMinChars: 0,
  renderLineHighlight: 'none',
  occurrencesHighlight: 'off',
  selectionHighlight: false,
  matchBrackets: 'never',
  bracketPairColorization: { enabled: false },
  guides: { indentation: false, bracketPairs: false, highlightActiveIndentation: false },
  renderWhitespace: 'none',
  tabSize: INDENT.length,
  overviewRulerLanes: 0,
  overviewRulerBorder: false,
  hideCursorInOverviewRuler: true,
  quickSuggestions: false,
  suggestOnTriggerCharacters: false,
  contextmenu: false,
  fontFamily: 'var(--font-sans)',
  fontSize: 15,
  lineHeight: 1.7,
  padding: { top: 32, bottom: 96 },
  // Measures the proportional face instead of counting characters, so a line of narrow letters still fills its width.
  wrappingStrategy: 'advanced',
}
