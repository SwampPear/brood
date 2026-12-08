export type DocRoot = `repo:${string}`

export type DocPath = string

export interface DocRef {
  root: DocRoot
  path: DocPath
}

export const refKey = (ref: DocRef) => `${ref.root}:${ref.path}`

export const sameRef = (a: DocRef | null, b: DocRef | null) => a !== null && b !== null && a.root === b.root && a.path === b.path

export const repoRoot = (name: string): DocRoot => `repo:${name}`

export const repoOf = (root: DocRoot) => root.slice('repo:'.length)

interface TreeFile {
  kind: 'file'
  path: DocPath
  name: string
}

interface TreeDir {
  kind: 'dir'
  path: DocPath
  name: string
  children: TreeEntry[]
}

export type TreeEntry = TreeFile | TreeDir

export type CreateKind = 'note' | 'file' | 'folder'

export interface TreeWatchMessage {
  type: 'changed'
}

export interface TreeRoot {
  root: DocRoot
  entries: TreeEntry[]
  // The name of the row heading the tree. Without one the entries stand on their own.
  label?: string
}

// A repo removed takes every document in it, so it names no path.
export type DocTreeChange = { kind: 'moved'; root: DocRoot; from: DocPath; to: DocPath } | { kind: 'removed'; root: DocRoot; path?: DocPath }

// The project is the one the change was made in, which may no longer be open by the time it is reported.
export type DocChange = DocTreeChange & { project: string }
