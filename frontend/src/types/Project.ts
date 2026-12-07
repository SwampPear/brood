import type { TreeEntry } from './Doc'

export interface ProjectSummary {
  name: string
}

export interface Project extends ProjectSummary {
  repos: Record<string, TreeEntry[]>
}
