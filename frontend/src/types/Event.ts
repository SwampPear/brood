import type { DocRoot } from './Doc'
import type { ExtensionSource } from './Extension'
import type { TerminalChange } from './Terminal'

// Something on disk changed under a root, whoever changed it; the root is worth reading again. Slept is the sweep having put a repo's dormant worktrees to sleep, terminal a shell's state having changed, agents a run having started or ended, automations an automation run or one of its steps having changed, and extension a file in one extension's folder having changed.
export type WorkspaceEvent =
  | { type: 'tree'; root: DocRoot }
  | { type: 'slept'; root: DocRoot; branches: string[]; freedBytes: number }
  | { type: 'terminal'; session: string; state: TerminalChange }
  | { type: 'agents' }
  | { type: 'automations' }
  | { type: 'extension'; source: ExtensionSource; name: string }
