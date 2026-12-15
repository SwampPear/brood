import { shikiToMonaco, textmateThemeToMonacoTheme } from '@shikijs/monaco'
import * as monaco from 'monaco-editor/editor/editor.api'
import type { NotebookSettings } from '@/types/Settings'
import type { Theme } from '@/types/Theme'
import { loadShikiGrammar, shikiHighlighter } from '@/utils/Highlighter'
import { syntaxOf, THEME_NAME } from '@/utils/Theme'

export { monaco }

const EDITOR_OPTIONS: monaco.editor.IStandaloneEditorConstructionOptions = {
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
  scrollbar: { vertical: 'hidden', horizontal: 'hidden', useShadows: false },
}

// A cell: as tall as its text, so the page scrolls rather than the editor.
const CELL_OPTIONS: monaco.editor.IStandaloneEditorConstructionOptions = {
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

// The person's settings are read once as the page opens, and brood reloads an open tab after they change.
let chosen: NotebookSettings | null = null

export function applySettings(settings: NotebookSettings) {
  chosen = settings
}

export function optionsOf(cell: boolean): monaco.editor.IStandaloneEditorConstructionOptions {
  const base = cell ? CELL_OPTIONS : EDITOR_OPTIONS
  if (!chosen) return base
  return {
    ...base,
    wordWrap: chosen.wordWrap ? 'on' : 'off',
    tabSize: chosen.tabSize,
    ...(cell && { lineNumbers: chosen.lineNumbers ? 'on' : 'off' }),
  }
}

// A sandboxed page has the origin null, which may start a worker from no address but one it made itself, so the worker's script is fetched and started from a blob.
globalThis.MonacoEnvironment = {
  getWorker: async () => {
    const script = await (await fetch(new URL('editor.worker.js', import.meta.url))).text()
    return new Worker(URL.createObjectURL(new Blob([script], { type: 'text/javascript' })))
  },
}

// Binds a language's grammar, loading it the first time. The theme is set last because shikiToMonaco resets Monaco's one global theme.
export async function loadLanguage(languageId: string, theme: Theme): Promise<void> {
  const shiki = await shikiHighlighter(theme)
  if (await loadShikiGrammar(shiki, languageId)) {
    if (!monaco.languages.getLanguages().some((one) => one.id === languageId)) monaco.languages.register({ id: languageId })
    shikiToMonaco(shiki, monaco as never)
  }
  const syntax = textmateThemeToMonacoTheme(shiki.getTheme(syntaxOf(theme))) as unknown as monaco.editor.IStandaloneThemeData
  const ground = theme.colors['sand-50']
  monaco.editor.defineTheme(THEME_NAME, {
    ...syntax,
    colors: {
      ...syntax.colors,
      'editor.background': ground,
      'editorGutter.background': ground,
      'minimap.background': ground,
      'editorStickyScroll.background': ground,
      'editorOverviewRuler.background': ground,
      'editor.lineHighlightBackground': theme.colors['sand-100'],
      'editor.lineHighlightBorder': '#00000000',
      'scrollbar.shadow': '#00000000',
    },
  })
  monaco.editor.setTheme(THEME_NAME)
}
