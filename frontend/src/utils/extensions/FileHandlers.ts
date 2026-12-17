import type { Extension, ExtensionFileHandler, NewFileType } from '@/types/Extension'
import { extensionOf } from '@/utils/core/Path'

export interface FileHandling {
  extension: Extension
  handler: ExtensionFileHandler
}

// The extension that shows a file in place of the editor, if one does.
export function fileHandlingOf(extensions: readonly Extension[], path: string): FileHandling | null {
  const fileExtension = extensionOf(path)
  for (const extension of extensions) {
    const handler = extension.files.find((one) => one.extensions.includes(fileExtension))
    if (handler) return { extension, handler }
  }
  return null
}

// The kinds of file the extensions open, each once, named for its extension: chart is Chart.
export const newFileTypesOf = (extensions: readonly Extension[]): NewFileType[] =>
  [...new Set(extensions.flatMap(({ files }) => files.flatMap((handler) => handler.extensions)))].map((extension) => ({
    extension,
    label: extension.charAt(0).toUpperCase() + extension.slice(1),
  }))

export const withExtension = (name: string, extension: string) => (extensionOf(name) === extension ? name : `${name}.${extension}`)
