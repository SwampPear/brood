export interface ProjectSummary {
  name: string
}

export interface Project extends ProjectSummary {
  path: string
}

// Scopes as utils/core/Scopes spells them: a project's name.
export type ScopeChange = { kind: 'renamed'; from: string; to: string } | { kind: 'removed'; scopes: string[] }
