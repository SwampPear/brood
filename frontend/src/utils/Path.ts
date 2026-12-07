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

export const joinPath = (folder: string, name: string) => (folder ? `${folder}/${name}` : name)

export const isInsideFolder = (path: string, folder: string) => path.startsWith(`${folder}/`)

// Where a path ends up once `from` has moved to `to`: itself, something inside it, or untouched.
export function rebasePath(path: string, from: string, to: string): string {
  if (path === from) return to
  return isInsideFolder(path, from) ? `${to}${path.slice(from.length)}` : path
}
