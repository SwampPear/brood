import type { TreeEntry } from './Doc'

export interface ProjectSummary {
  name: string
  path: string
}

export interface Project extends ProjectSummary {
  entries: TreeEntry[]
  repos: Record<string, TreeEntry[]>
}
