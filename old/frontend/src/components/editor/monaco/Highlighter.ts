import { shikiToMonaco, textmateThemeToMonacoTheme } from '@shikijs/monaco'
import type * as Monaco from 'monaco-editor'
import type { Highlighter } from 'shiki'
import { editorPaintOf, THEMES } from '@/utils/core/Themes'
import { loadShikiGrammar, shikiHighlighter } from '@/utils/editor/Highlighter'
import type { MonacoApi } from './Monaco'

// Binds a language's grammar, loading it the first time. The theme is set last because shikiToMonaco resets Monaco's one global theme to the first Shiki loaded.
export async function loadLanguage(monaco: MonacoApi, languageId: string, themeId: string): Promise<boolean> {
  const shiki = await shikiHighlighter()
  const known = await loadShikiGrammar(shiki, languageId)

  if (known) {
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
        'scrollbar.shadow': '#00000000',
      },
    })
  }
}
