export interface ProjectSummary {
  name: string
}

export interface Project extends ProjectSummary {
  path: string
}

// Scopes as utils/Scopes spells them: a profile's name, or a project as that profile knows it.
export type ScopeChange = { kind: 'renamed'; from: string; to: string } | { kind: 'removed'; scopes: string[] }
