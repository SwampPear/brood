// A branch of a repo, a checkout of it, or both.
export interface Branch {
  name: string // A checkout's folder when it is on no branch.
  root: string | null // Its checkout's, or null for a branch checked out nowhere.
  detached: boolean
  locked: boolean
  outside: boolean // Made outside the project, so not brood's to delete.
}
