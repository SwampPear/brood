import type { IconName } from '@/components/icon/Icon'
import { extensionOf } from '@/utils/core/Path'

const IMAGE_EXTENSIONS = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'avif', 'bmp', 'svg']

export const isImagePath = (path: string) => IMAGE_EXTENSIONS.includes(extensionOf(path))

export function iconFor(path: string): IconName {
  const extension = extensionOf(path)
  if (isImagePath(path)) return 'image'
  if (extension === 'ipynb') return 'notebook'
  if (extension === 'chart') return 'workflow'
  return extension === 'md' || extension === 'pdf' ? 'file-text' : 'file'
}

// A note is titled by its basename, and its extension moves to a tag.
export function displayName(name: string) {
  return extensionOf(name) === 'md' ? name.slice(0, -'.md'.length) : name
}

export function fileTag(name: string) {
  const extension = extensionOf(name)
  return extension === 'md' ? null : extension || null
}
