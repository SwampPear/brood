import type * as Monaco from 'monaco-editor'

export const EDITOR_OPTIONS: Monaco.editor.IStandaloneEditorConstructionOptions = {
  automaticLayout: true,
  wordWrap: 'on',
  smoothScrolling: true,
  cursorBlinking: 'smooth',
  scrollBeyondLastLine: false,
  tabSize: 2,
  minimap: { enabled: false },
  stickyScroll: { enabled: false },
  lineNumbers: 'on',
  folding: true,
  renderWhitespace: 'selection',
  bracketPairColorization: { enabled: true },
  fontLigatures: true,
  padding: { top: 16, bottom: 64 },
  // Monaco draws its own scrollbars, which the app's scrollbar-width rule cannot reach.
  scrollbar: { vertical: 'hidden', horizontal: 'hidden', useShadows: false },
}
