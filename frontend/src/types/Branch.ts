export interface Branch {
  name: string
  // Where its checkout is or would be: a path inside the project, in .brood/worktrees/<repo> for a branch's own, or an absolute path for a worktree made elsewhere.
  folder: string
  checkedOut: boolean
  primary: boolean
  outside: boolean
  detached: boolean
  locked: boolean
  // Its folder was deleted by hand; git still lists it until it is pruned.
  prunable: boolean
  // Only on origin, with no local branch yet.
  remoteOnly: boolean
}

export interface BranchList {
  branches: Branch[]
  // The branches whose worktrees are shown beside the repo.
  open: string[]
}
