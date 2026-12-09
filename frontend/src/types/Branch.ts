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
  // Taken off disk to be woken by opening it; gone when its branch was deleted while it slept.
  asleep?: boolean
  sleptAt?: string
  gone?: boolean
  // Files kept for it that are not in its checkout: an asleep branch's, or a woken one's that could not go back.
  setAside?: string[]
  // Why what is kept for it is not a plain sleep: a sleep git cut short, a record that will not read, or files with no record.
  sleepProblem?: string
  // A worktree's, as a candidate for sleep: when it was last worked in, whether that is longer ago than the profile allows, and why it cannot sleep.
  lastActivity?: string
  dormant?: boolean
  blocked?: string
}

export interface BranchList {
  branches: Branch[]
  // The branches whose worktrees are shown beside the repo.
  open: string[]
}

export interface SleepResult extends BranchList {
  slept: string[]
  blocked: { name: string; reason: string }[]
  freedBytes: number
}
