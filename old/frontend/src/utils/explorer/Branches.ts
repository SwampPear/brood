import type { Branch } from '@/types/Branch'
import { deleteJson, getJson, postJson } from '@/utils/core/Api'

interface CheckedOut {
  root: string
}

// A repo's checkouts, and then its local branches with none.
export const readBranches = (project: string, repo: string) => getJson<Branch[]>(`/api/branches?${new URLSearchParams({ project, repo })}`)

// Cuts a branch into a worktree of its own, and answers its root.
export const createBranch = async (project: string, repo: string, name: string) =>
  (await postJson<CheckedOut>('/api/branches', { project, repo, name })).root

// The root of a branch's checkout, made when it has none.
export const openBranch = async (project: string, repo: string, branch: string) =>
  (await postJson<CheckedOut>('/api/worktrees', { project, repo, branch })).root

// Keeps the branch. Git refuses a worktree with changes in it.
export const deleteWorktree = (project: string, root: string) => deleteJson(`/api/worktrees?${new URLSearchParams({ project, root })}`)
