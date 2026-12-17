import type { IconName } from '@/components/icon/Icon'
import type { TerminalAgentId } from '@/types/Terminal'

interface TerminalAgentLook {
  label: string
  icon: IconName
}

// What each program a terminal can open as is called and looks like, in the order they are offered.
export const TERMINAL_AGENT_LOOKS: Record<TerminalAgentId, TerminalAgentLook> = {
  claude: { label: 'Claude Code', icon: 'claude' },
  muse: { label: 'Muse Code', icon: 'muse' },
  codex: { label: 'Codex', icon: 'codex' },
}

export const TERMINAL_AGENT_IDS = Object.keys(TERMINAL_AGENT_LOOKS) as TerminalAgentId[]

export const isTerminalAgentId = (value: unknown): value is TerminalAgentId => TERMINAL_AGENT_IDS.some((id) => id === value)
