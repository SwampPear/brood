import type * as Monaco from 'monaco-editor'
import type { Theme } from '@/types/Theme'

export type MonacoApi = typeof Monaco

let loading: Promise<MonacoApi> | null = null

// Monaco is large, so it is fetched the first time an editor mounts and never on the page's first paint.
export function loadMonaco(): Promise<MonacoApi> {
  loading ??= (async () => {
    const monaco = (await import('monaco-editor/editor/editor.api')) as unknown as MonacoApi
    await import('monaco-editor/basic-languages/monaco.contribution')
    installWorkerEnvironment()
    return monaco
  })()
  return loading
}

// Bundled rather than fetched from a CDN, so the editor works offline. Only the base worker: the languages are colored by Monaco's own tokenizers, which need none.
function installWorkerEnvironment() {
  if (globalThis.MonacoEnvironment) return
  globalThis.MonacoEnvironment = {
    getWorker: () => new Worker(new URL('monaco-editor/editor/editor.worker', import.meta.url), { type: 'module' }),
  }
}

// Monaco's colors are hex without the hash in rules and with it in `colors`.
const bare = (color: string) => color.replace('#', '')

// The editor painted from the app's theme slots, on the raised surface the panels use.
export function defineTheme(monaco: MonacoApi, theme: Theme): string {
  const id = `brood-${theme.id}`
  const { colors } = theme
  monaco.editor.defineTheme(id, {
    base: theme.scheme === 'dark' ? 'vs-dark' : 'vs',
    inherit: true,
    rules: [{ token: '', foreground: bare(colors.fg) }],
    colors: {
      'editor.background': colors['surface-raised'],
      'editor.foreground': colors.fg,
      'editorGutter.background': colors['surface-raised'],
      'editorLineNumber.foreground': colors['fg-faint'],
      'editorLineNumber.activeForeground': colors['fg-muted'],
      'editor.lineHighlightBackground': colors['surface-hover'],
      'editor.lineHighlightBorder': '#00000000',
      'editorCursor.foreground': colors.accent,
      'editor.selectionBackground': `${colors.accent}44`,
      'editorWidget.background': colors['surface-hover'],
      'editorWidget.border': colors.border,
      'scrollbar.shadow': '#00000000',
    },
  })
  return id
}
