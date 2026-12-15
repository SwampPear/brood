import type { Extension, ExtensionFileHandler } from '@/types/Extension'
import { extensionOf } from '@/utils/core/Path'

export interface FileHandling {
  extension: Extension
  handler: ExtensionFileHandler
}

// The server lists brood's own extensions, then the user's, then the project's, and the nearest one to claim a kind of file has it.
export function fileHandlingOf(extensions: readonly Extension[], path: string): FileHandling | null {
  const fileExtension = extensionOf(path)
  for (const extension of [...extensions].reverse()) {
    if (extension.error !== undefined) continue
    const handler = extension.files?.find((one) => one.extensions.includes(fileExtension))
    if (handler) return { extension, handler }
  }
  return null
}
