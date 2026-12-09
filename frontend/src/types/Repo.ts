export type RepoGit = 'none' | 'local' | 'remote'

export interface RepoDetails {
  name: string
  isRepository: boolean
  remoteUrl?: string
  defaultBranch?: string
}

export interface RepoCreate {
  name: string
  git: RepoGit
  // Required for a remote, ignored otherwise.
  remoteUrl?: string
  // What to clone or start on; main when left out.
  branch?: string
}
