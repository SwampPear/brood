import { shikiToMonaco, textmateThemeToMonacoTheme } from '@shikijs/monaco'
import type * as Monaco from 'monaco-editor'
import { bundledLanguages, createHighlighter, type Highlighter } from 'shiki'
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript'
import { editorPaintOf, THEMES } from '@/utils/Themes'
import { PLAIN, shikiIdFor } from './Languages'
import type { MonacoApi } from './Monaco'

const SYNTAX = [...new Set(THEMES.map((theme) => editorPaintOf(theme).syntax))]

const SEED = ['markdown', 'json', 'typescript', 'javascript', 'bash', 'python']

let starting: Promise<Highlighter> | null = null
const loaded = new Set<string>(SEED)

// The JavaScript regex engine rather than oniguruma's WebAssembly, which would have to be fetched; forgiving, so a grammar it cannot express highlights less rather than failing.
function highlighter(): Promise<Highlighter> {
  starting ??= createHighlighter({ themes: SYNTAX, langs: SEED, engine: createJavaScriptRegexEngine({ forgiving: true }) }).then(named)
  return starting
}

// shikiToMonaco routes monaco.editor.setTheme through Shiki, so every name the editor is set to has to be one Shiki knows.
function named(shiki: Highlighter): Highlighter {
  for (const theme of THEMES) shiki.loadThemeSync({ ...shiki.getTheme(editorPaintOf(theme).syntax), name: theme.id })
  return shiki
}

// Binds a language's grammar, loading it the first time. The theme is set last because shikiToMonaco resets Monaco's one global theme to the first Shiki loaded.
export async function loadLanguage(monaco: MonacoApi, languageId: string, themeId: string): Promise<boolean> {
  const shiki = await highlighter()
  const shikiId = shikiIdFor(languageId)
  const known = languageId !== PLAIN && shikiId in bundledLanguages

  if (known) {
    if (!loaded.has(shikiId)) {
      await shiki.loadLanguage(shikiId as keyof typeof bundledLanguages)
      loaded.add(shikiId)
    }
    if (!monaco.languages.getLanguages().some((one) => one.id === languageId)) monaco.languages.register({ id: languageId })
    shikiToMonaco(shiki, monaco as never)
  }

  paintGround(monaco, shiki)
  monaco.editor.setTheme(themeId)
  return known
}

function paintGround(monaco: MonacoApi, shiki: Highlighter) {
  for (const theme of THEMES) {
    const paint = editorPaintOf(theme)
    const syntax = textmateThemeToMonacoTheme(shiki.getTheme(paint.syntax)) as unknown as Monaco.editor.IStandaloneThemeData
    monaco.editor.defineTheme(theme.id, {
      ...syntax,
      colors: {
        ...syntax.colors,
        'editor.background': paint.ground,
        'editorGutter.background': paint.ground,
        'minimap.background': paint.ground,
        'editorStickyScroll.background': paint.ground,
        'editorOverviewRuler.background': paint.ground,
        'editor.lineHighlightBackground': paint.caretLine,
        'editor.lineHighlightBorder': '#00000000',
        'editorRuler.foreground': paint.ruler,
        'scrollbar.shadow': '#00000000',
      },
    })
  }
}
