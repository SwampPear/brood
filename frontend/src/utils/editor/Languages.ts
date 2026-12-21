import { basename, extensionOf } from '@/utils/core/Path'
import type { MonacoApi } from '@/utils/editor/Monaco'

const PLAIN = 'plaintext'

// The language Monaco knows the file by, from its name or its extension.
export function languageForPath(monaco: MonacoApi, path: string): string {
  const name = basename(path).toLowerCase()
  const extension = extensionOf(path)
  for (const language of monaco.languages.getLanguages()) {
    if (language.filenames?.some((one) => one.toLowerCase() === name)) return language.id
    if (extension && language.extensions?.some((one) => one.toLowerCase() === `.${extension}`)) return language.id
  }
  return PLAIN
}
