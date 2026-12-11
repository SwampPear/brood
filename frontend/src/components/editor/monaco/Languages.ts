import { basename, extensionOf } from '@/utils/core/Path'
import type { MonacoApi } from './Monaco'

export const PLAIN = 'plaintext'

export function languageForPath(monaco: MonacoApi, path: string): string {
  const name = basename(path).toLowerCase()
  const extension = extensionOf(path)

  for (const language of monaco.languages.getLanguages()) {
    if (language.filenames?.some((one) => one.toLowerCase() === name)) return language.id
    if (extension && language.extensions?.some((one) => one.toLowerCase() === `.${extension}`)) return language.id
  }
  return PLAIN
}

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

export function shikiIdFor(languageId: string): string {
  return SHIKI_ID[languageId] ?? languageId
}
