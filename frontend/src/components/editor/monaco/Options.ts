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
  // Monaco draws its own scrollbars, which the app's scrollbar-width rule cannot reach.
  scrollbar: { vertical: 'hidden', horizontal: 'hidden', useShadows: false },
}

// A notebook cell: as tall as its text, so the page scrolls rather than the editor.
export const CELL_OPTIONS: Monaco.editor.IStandaloneEditorConstructionOptions = {
  ...EDITOR_OPTIONS,
  minimap: { enabled: false },
  lineNumbers: 'off',
  folding: false,
  glyphMargin: false,
  lineDecorationsWidth: 12,
  overviewRulerLanes: 0,
  renderLineHighlight: 'none',
  padding: { top: 8, bottom: 8 },
  scrollbar: { ...EDITOR_OPTIONS.scrollbar, alwaysConsumeMouseWheel: false },
}
