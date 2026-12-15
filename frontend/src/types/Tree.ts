export const PROJECT_ROOT = 'project' // The root that is the project's own notes.

export interface TreeEntry {
  kind: 'file' | 'dir'
  path: string // From its root, with slashes.
  name: string
  children?: TreeEntry[] // A folder's, and a file has none.
}

export interface TreeRoot {
  root: string // `project`, or `repo:<name>`.
  label: string
  entries: TreeEntry[]
}

export interface Tree {
  project: string | null // The project folder these roots were read from.
  roots: TreeRoot[]
}
