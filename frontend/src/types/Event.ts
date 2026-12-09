import type { DocRoot } from './Doc'
import type { TerminalChange } from './Terminal'

// Something on disk changed under a root, whoever changed it, and the root is worth reading again; or a shell's state changed.
export type WorkspaceEvent = { type: 'tree'; root: DocRoot } | { type: 'terminal'; session: string; state: TerminalChange }
