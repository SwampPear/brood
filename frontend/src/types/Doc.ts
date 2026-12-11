export const PROJECT_ROOT = 'project'

export type DocRoot = typeof PROJECT_ROOT | `repo:${string}`

export type DocPath = string

export interface DocRef {
  root: DocRoot
  path: DocPath
}

// A repo removed takes every document in it, so it names no path.
export type DocTreeChange =
  | { kind: 'moved'; root: DocRoot; from: DocPath; to: DocPath }
  | { kind: 'removed'; root: DocRoot; path?: DocPath }
  | { kind: 'roots-removed'; roots: DocRoot[] }
  | { kind: 'repo-renamed'; from: string; to: string }

// The scope is the project the change was made in, which may no longer be open by the time it is reported.
export type DocChange = DocTreeChange & { scope: string }
