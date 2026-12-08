import type { DocRoot } from './Doc'

// Something on disk changed under a root, whoever changed it; the root is worth reading again.
export type WorkspaceEvent = { type: 'tree'; root: DocRoot }
