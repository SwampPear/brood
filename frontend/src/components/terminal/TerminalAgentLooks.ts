import type { IconName } from '@/components/core/icon/Icon'

interface TerminalAgentLook {
  label: string
  icon: IconName
}

const LOOKS: Record<string, TerminalAgentLook> = {
  claude: { label: 'Claude Code', icon: 'claude' },
  muse: { label: 'Muse Code', icon: 'muse' },
  codex: { label: 'Codex', icon: 'codex' },
}

// An agent the backend lists that the page has no look for is still drawn, by its id.
export const terminalAgentLookOf = (id: string): TerminalAgentLook => LOOKS[id] ?? { label: id, icon: 'terminal' }
