import type { DocRoot } from './Doc'

// Something on disk changed under a root, whoever changed it; the root is worth reading again. Slept is the sweep having put a repo's dormant worktrees to sleep.
export type WorkspaceEvent = { type: 'tree'; root: DocRoot } | { type: 'slept'; root: DocRoot; branches: string[]; freedBytes: number }
