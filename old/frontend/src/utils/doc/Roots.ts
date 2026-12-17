import { PROJECT_ROOT, type DocRef, type DocRoot, type DocTreeChange } from '@/types/Doc'

export const refKey = (ref: DocRef) => `${ref.root}:${ref.path}`

export const sameRef = (a: DocRef | null, b: DocRef | null) => a !== null && b !== null && a.root === b.root && a.path === b.path

export const repoRoot = (name: string): DocRoot => `repo:${name}`

export const worktreeRoot = (name: string, branch: string): DocRoot => `repo:${name}:${branch}`

export const isRepoRoot = (root: DocRoot) => root.startsWith('repo:')

export const isRoot = (value: unknown): value is DocRoot => typeof value === 'string' && (value === PROJECT_ROOT || isRepoRoot(value as DocRoot))

// A worktree open beside its repo is repo:<name>:<branch>; git takes no colon in a branch's name.
export const repoOf = (root: DocRoot) => root.slice('repo:'.length).split(':')[0]

export const worktreeBranchOf = (root: DocRoot): string | undefined => root.slice('repo:'.length).split(':')[1]

// The same root under a repo's new name, a worktree's branch kept.
export const withRepoRenamed = (root: DocRoot, from: string, to: string): DocRoot =>
  isRepoRoot(root) && repoOf(root) === from
    ? (`repo:${[to, worktreeBranchOf(root)].filter((part) => part !== undefined).join(':')}` as DocRoot)
    : root

// Whether a change takes a whole root away. A repo removed takes its worktrees with it, since their folders go too.
export function isRootRemovedBy(change: DocTreeChange, root: DocRoot): boolean {
  if (change.kind === 'roots-removed') return change.roots.includes(root)
  if (change.kind !== 'removed' || change.path !== undefined) return false
  const removedRepo = isRepoRoot(change.root) && worktreeBranchOf(change.root) === undefined
  return root === change.root || (removedRepo && isRepoRoot(root) && repoOf(root) === repoOf(change.root))
}
