import type { DocPath, DocRoot } from './Doc'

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

export type GitChange = 'added' | 'modified' | 'removed' | 'renamed' | 'conflicted'

export interface TreeRoot {
  root: DocRoot
  entries: TreeEntry[]
  // The name of the row heading the tree. Without one the entries stand on their own.
  label?: string
  // A repository's: what the working tree did to each path, and the files git ignores. Ignored folders are already left out of the entries.
  changes?: Record<DocPath, GitChange>
  ignored?: DocPath[]
  // What a repository's open checkout is on, empty for a detached HEAD; absent for a folder of no repository.
  branch?: string
}
