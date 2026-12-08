import type * as Monaco from 'monaco-editor'

export const EDITOR_OPTIONS: Monaco.editor.IStandaloneEditorConstructionOptions = {
  automaticLayout: true,
  wordWrap: 'on',
  smoothScrolling: true,
  cursorBlinking: 'smooth',
  scrollBeyondLastLine: false,
  tabSize: 2,
  minimap: { enabled: true },
  lineNumbers: 'on',
  folding: true,
  renderWhitespace: 'selection',
  bracketPairColorization: { enabled: true },
  fontLigatures: true,
  padding: { top: 32, bottom: 96 },
  rulers: [80, 100],
  // Monaco draws its own scrollbars, which the app's scrollbar-width rule cannot reach.
  scrollbar: { vertical: 'hidden', horizontal: 'hidden', useShadows: false },
}
