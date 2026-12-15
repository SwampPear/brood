import { PROJECT_ROOT, type TreeRoot } from '@/types/Tree'

const REPO_ROOT = /^repo:([^:]+)(?::(.+))?$/

// The repo a root is a checkout of, or null for the project's own notes.
export const repoOf = (root: string) => REPO_ROOT.exec(root)?.[1] ?? null

// The folder of a worktree in its repo's worktrees folder, or its whole path when it was made anywhere else; null for a repo's own checkout and the notes.
const worktreeFolderOf = (root: string) => REPO_ROOT.exec(root)?.[2] ?? null

export const isWorktree = (root: string) => worktreeFolderOf(root) !== null

// Whether brood made it, and so may delete it: the daemon refuses one made outside the project.
export const isOwnWorktree = (root: string) => isWorktree(root) && !worktreeFolderOf(root)!.startsWith('/')

// What a checkout is called: the branch it is on, or a worktree's folder when it is on none.
export const checkoutNameOf = (tree: TreeRoot) => (isWorktree(tree.root) ? tree.label : tree.branch || 'detached')

// The checkout whose tabs are on show, and where a terminal opens: the one chosen, or its repo's own once it has gone, else the project's first. Only a project with no repo has nowhere but its own folder.
export function checkoutOnShow(roots: TreeRoot[], chosen: string | undefined): string {
  const has = (root: string) => roots.some((tree) => tree.root === root)
  if (chosen !== undefined && has(chosen)) return chosen
  const own = chosen === undefined ? null : `repo:${repoOf(chosen)}`
  if (own !== null && has(own)) return own
  return roots.find((tree) => repoOf(tree.root) !== null)?.root ?? PROJECT_ROOT
}
