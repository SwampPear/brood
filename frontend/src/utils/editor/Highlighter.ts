import { bundledLanguages, createHighlighter, type Highlighter } from 'shiki'
import { createJavaScriptRegexEngine } from 'shiki/engine/javascript'
import { editorPaintOf, THEMES } from '@/utils/core/Themes'

export const PLAIN = 'plaintext'

const SYNTAX = [...new Set(THEMES.map((theme) => editorPaintOf(theme).syntax))]

const SEED = ['markdown', 'json', 'typescript', 'javascript', 'bash', 'python']

const SHIKI_ID: Record<string, string> = {
  objective: 'objective-c',
  'objective-c': 'objc',
  sb: 'plaintext',
  st: 'plaintext',
  ecl: 'plaintext',
  apex: 'apex',
  aes: 'plaintext',
  freemarker2: 'plaintext',
  cameligo: 'plaintext',
  pascaligo: 'plaintext',
  flow9: 'plaintext',
  redshift: 'sql',
  msdax: 'sql',
  mysql: 'sql',
  pgsql: 'sql',
  sophia: 'plaintext',
  qsharp: 'plaintext',
  restructuredtext: 'rst',
  scheme: 'scheme',
  shell: 'shellscript',
  sh: 'shellscript',
  bat: 'bat',
  ini: 'ini',
  m3: 'plaintext',
}

let starting: Promise<Highlighter> | null = null
const loaded = new Set<string>(SEED)

const shikiIdFor = (languageId: string) => SHIKI_ID[languageId] ?? languageId

// shikiToMonaco routes monaco.editor.setTheme through Shiki, so every name the editor is set to has to be one Shiki knows.
function named(shiki: Highlighter): Highlighter {
  for (const theme of THEMES) shiki.loadThemeSync({ ...shiki.getTheme(editorPaintOf(theme).syntax), name: theme.id })
  return shiki
}

// The JavaScript regex engine rather than oniguruma's WebAssembly, which would have to be fetched; forgiving, so a grammar it cannot express highlights less rather than failing.
export function shikiHighlighter(): Promise<Highlighter> {
  starting ??= createHighlighter({ themes: SYNTAX, langs: SEED, engine: createJavaScriptRegexEngine({ forgiving: true }) }).then(named)
  return starting
}

// Loads a language's grammar into Shiki the first time, and says whether Shiki has one.
export async function loadShikiGrammar(shiki: Highlighter, languageId: string): Promise<boolean> {
  const shikiId = shikiIdFor(languageId)
  if (languageId === PLAIN || !(shikiId in bundledLanguages)) return false
  if (!loaded.has(shikiId)) {
    await shiki.loadLanguage(shikiId as keyof typeof bundledLanguages)
    loaded.add(shikiId)
  }
  return true
}

export async function highlightToHtml(code: string, languageId: string, themeId: string): Promise<string> {
  const shiki = await shikiHighlighter()
  const known = await loadShikiGrammar(shiki, languageId)
  return shiki.codeToHtml(code, { lang: known ? shikiIdFor(languageId) : 'text', theme: themeId })
}
