import { deleteJson, postJson } from '@/utils/core/Api'

export type RepoGit = 'none' | 'local' | 'remote'

export interface NewRepo {
  name: string
  git: RepoGit
  remoteUrl: string // Only a remote's is read.
}

interface Made {
  root: string
}

// Makes a repo in the project, cloned when it is a remote's, and answers its root.
export const createRepo = async (project: string, repo: NewRepo) => (await postJson<Made>('/api/repos', { project, ...repo })).root

// Deletes a repo from disk with its worktrees, and ends the shells in them.
export const deleteRepo = (project: string, repo: string) => deleteJson<null>(`/api/repos?${new URLSearchParams({ project, repo })}`)
