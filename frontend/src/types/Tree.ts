export const PROJECT_ROOT = 'project' // The root that is the project's own notes.

export interface TreeEntry {
  kind: 'file' | 'dir'
  path: string // From its root, with slashes.
  name: string
  children?: TreeEntry[] // A folder's, and a file has none.
}

export interface TreeRoot {
  root: string // `project`, `repo:<name>` for a repo's own checkout, or `repo:<name>:<folder>` for a worktree.
  label: string
  branch: string | null // What a repository's checkout is on, empty when that is no branch; null for the notes and a plain folder.
  entries: TreeEntry[]
}

export interface Tree {
  project: string | null // The project folder these roots were read from.
  roots: TreeRoot[]
}
