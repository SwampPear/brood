export interface ProjectSummary {
  name: string
}

export interface Project extends ProjectSummary {
  path: string
  // A folder opened where it stands: deleting the project only forgets it.
  linked: boolean
}

export type ProjectChange = { kind: 'renamed'; from: string; to: string } | { kind: 'removed'; names: string[] }
