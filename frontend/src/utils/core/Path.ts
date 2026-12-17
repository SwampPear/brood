export const basename = (path: string) => path.slice(path.lastIndexOf('/') + 1)

export function extensionOf(path: string): string {
  const name = basename(path).toLowerCase()
  const dot = name.lastIndexOf('.')
  return dot > 0 ? name.slice(dot + 1) : ''
}

// The folder a path is in, empty at the top of its root.
export const parentOf = (path: string) => path.slice(0, Math.max(path.lastIndexOf('/'), 0))

export const joinPath = (folder: string, name: string) => (folder ? `${folder}/${name}` : name)
