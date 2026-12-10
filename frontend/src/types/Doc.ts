export const PROJECT_ROOT = 'project'

export type DocRoot = typeof PROJECT_ROOT | `repo:${string}`

export type DocPath = string

export interface DocRef {
  root: DocRoot
  path: DocPath
}

export const refKey = (ref: DocRef) => `${ref.root}:${ref.path}`

export const sameRef = (a: DocRef | null, b: DocRef | null) => a !== null && b !== null && a.root === b.root && a.path === b.path

export const repoRoot = (name: string): DocRoot => `repo:${name}`

export const worktreeRoot = (name: string, branch: string): DocRoot => `repo:${name}:${branch}`

// A worktree open beside its repo is repo:<name>:<branch>; git takes no colon in a branch's name.
export const repoOf = (root: DocRoot) => root.slice('repo:'.length).split(':')[0]

export const worktreeBranchOf = (root: DocRoot): string | undefined => root.slice('repo:'.length).split(':')[1]

// The same root under a repo's new name, a worktree's branch kept.
export const withRepoRenamed = (root: DocRoot, from: string, to: string): DocRoot =>
  isRepoRoot(root) && repoOf(root) === from
    ? (`repo:${[to, worktreeBranchOf(root)].filter((part) => part !== undefined).join(':')}` as DocRoot)
    : root

export const isRepoRoot = (root: DocRoot) => root.startsWith('repo:')

export const isRoot = (value: unknown): value is DocRoot => typeof value === 'string' && (value === PROJECT_ROOT || isRepoRoot(value as DocRoot))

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

// A repo removed takes every document in it, so it names no path.
export type DocTreeChange =
  | { kind: 'moved'; root: DocRoot; from: DocPath; to: DocPath }
  | { kind: 'removed'; root: DocRoot; path?: DocPath }
  | { kind: 'roots-removed'; roots: DocRoot[] }
  | { kind: 'repo-renamed'; from: string; to: string }

// Whether a change takes a whole root away. A repo removed takes its worktrees with it, since their folders go too.
export function isRootRemovedBy(change: DocTreeChange, root: DocRoot): boolean {
  if (change.kind === 'roots-removed') return change.roots.includes(root)
  if (change.kind !== 'removed' || change.path !== undefined) return false
  const removedRepo = isRepoRoot(change.root) && worktreeBranchOf(change.root) === undefined
  return root === change.root || (removedRepo && isRepoRoot(root) && repoOf(root) === repoOf(change.root))
}

// The scope is the project the change was made in, which may no longer be open by the time it is reported.
export type DocChange = DocTreeChange & { scope: string }
