export type RepoGit = 'none' | 'local' | 'remote'

export interface RepoCreate {
  name: string
  git: RepoGit
  // Required for a remote, ignored otherwise.
  remoteUrl?: string
  // What to clone or start on; main when left out.
  branch?: string
}
