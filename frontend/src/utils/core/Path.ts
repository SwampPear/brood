export const basename = (path: string) => path.slice(path.lastIndexOf('/') + 1)

export function extensionOf(path: string): string {
  const name = basename(path).toLowerCase()
  const dot = name.lastIndexOf('.')
  return dot > 0 ? name.slice(dot + 1) : ''
}
