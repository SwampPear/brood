import { bundledLanguages, createHighlighter, type Highlighter } from 'shiki'
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript'
import type { Theme } from '@/types/Theme'
import { syntaxOf, THEME_NAME } from '@/utils/Theme'

export const PLAIN = 'plaintext'

const SEED = ['markdown', 'json', 'python']

let starting: Promise<Highlighter> | null = null
const loaded = new Set<string>(SEED)

// The JavaScript regex engine rather than oniguruma's WebAssembly, which would have to be fetched; forgiving, so a grammar it cannot express highlights less rather than failing.
export function shikiHighlighter(theme: Theme): Promise<Highlighter> {
  starting ??= createHighlighter({ themes: [syntaxOf(theme)], langs: SEED, engine: createJavaScriptRegexEngine({ forgiving: true }) }).then(
    (shiki) => {
      shiki.loadThemeSync({ ...shiki.getTheme(syntaxOf(theme)), name: THEME_NAME })
      return shiki
    },
  )
  return starting
}

// Loads a language's grammar into Shiki the first time, and says whether Shiki has one.
export async function loadShikiGrammar(shiki: Highlighter, languageId: string): Promise<boolean> {
  if (languageId === PLAIN || !(languageId in bundledLanguages)) return false
  if (!loaded.has(languageId)) {
    await shiki.loadLanguage(languageId as keyof typeof bundledLanguages)
    loaded.add(languageId)
  }
  return true
}

export async function highlightToHtml(code: string, languageId: string, theme: Theme): Promise<string> {
  const shiki = await shikiHighlighter(theme)
  const known = await loadShikiGrammar(shiki, languageId)
  return shiki.codeToHtml(code, { lang: known ? languageId : 'text', theme: THEME_NAME })
}
