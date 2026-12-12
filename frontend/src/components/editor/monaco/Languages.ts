import { basename, extensionOf } from '@/utils/core/Path'
import { PLAIN } from '@/utils/editor/Highlighter'
import type { MonacoApi } from './Monaco'

export function languageForPath(monaco: MonacoApi, path: string): string {
  const name = basename(path).toLowerCase()
  const extension = extensionOf(path)

  for (const language of monaco.languages.getLanguages()) {
    if (language.filenames?.some((one) => one.toLowerCase() === name)) return language.id
    if (extension && language.extensions?.some((one) => one.toLowerCase() === `.${extension}`)) return language.id
  }
  return PLAIN
}
