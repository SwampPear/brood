import type { Extension, ExtensionFileHandler } from '@/types/Extension'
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
