export interface Branch {
  name: string
  // Where its checkout is or would be: a folder beside local, or an absolute path for a worktree made elsewhere.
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
  active: string
}
