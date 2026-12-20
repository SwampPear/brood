export interface Project {
  name: string
  folder: string // Its identity: two projects can share a name.
}

export interface Projects {
  open: string | null // The open project's folder.
  projects: Project[]
}
