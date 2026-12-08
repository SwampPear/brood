export interface ProjectSummary {
  name: string
}

export interface Project extends ProjectSummary {
  path: string
}

export type ProjectChange = { kind: 'renamed'; from: string; to: string } | { kind: 'removed'; names: string[] }
