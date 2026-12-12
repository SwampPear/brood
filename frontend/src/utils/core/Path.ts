export function basename(path: string): string {
  return path.slice(path.lastIndexOf('/') + 1)
}

export function extensionOf(path: string): string {
  const name = basename(path).toLowerCase()
  const dot = name.lastIndexOf('.')
  return dot > 0 ? name.slice(dot + 1) : ''
}

export function parentOf(path: string): string {
  const cut = path.lastIndexOf('/')
  return cut === -1 ? '' : path.slice(0, cut)
}

export function ancestorsOf(path: string): string[] {
  const folders = path.split('/').slice(0, -1)
  return folders.map((_, index) => folders.slice(0, index + 1).join('/'))
}

// The image types the backend serves for a document to show.
const IMAGE_EXTENSIONS = ['png', 'jpg', 'jpeg', 'gif', 'webp', 'avif', 'bmp', 'svg']

export const isImagePath = (path: string) => IMAGE_EXTENSIONS.includes(extensionOf(path))

function decodedOrNull(written: string): string | null {
  try {
    return decodeURIComponent(written)
  } catch {
    return null
  }
}

// A link written in a document, as a path from the root the document is in; null for a URL of its own, an absolute path, or one that climbs out of the root.
export function resolveFrom(documentPath: string, link: string): string | null {
  if (/^[a-z][a-z0-9+.-]*:/i.test(link) || link.startsWith('/') || link.startsWith('#') || link === '') return null
  const parts = parentOf(documentPath).split('/').filter(Boolean)
  for (const written of link.split(/[?#]/)[0].split('/')) {
    const part = decodedOrNull(written)
    if (part === null) return null
    if (part === '..') {
      if (parts.length === 0) return null
      parts.pop()
    } else if (part !== '.' && part !== '') parts.push(part)
  }
  return parts.join('/')
}

export const joinPath = (folder: string, name: string) => (folder ? `${folder}/${name}` : name)

export const isInsideFolder = (path: string, folder: string) => path.startsWith(`${folder}/`)

// Where a path ends up once `from` has moved to `to`: itself, something inside it, or untouched.
export function rebasePath(path: string, from: string, to: string): string {
  if (path === from) return to
  return isInsideFolder(path, from) ? `${to}${path.slice(from.length)}` : path
}
