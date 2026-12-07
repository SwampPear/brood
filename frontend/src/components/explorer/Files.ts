import type { IconName } from '@/components/core/icon/Icon'
import { extensionOf } from '@/utils/Path'

const IMAGE = ['png', 'webp', 'jpg', 'jpeg', 'gif', 'bmp', 'svg', 'avif']

export function iconFor(path: string): IconName {
  const extension = extensionOf(path)
  if (IMAGE.includes(extension)) return 'image'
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
