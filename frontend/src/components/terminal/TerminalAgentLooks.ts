import type { IconName } from '@/components/core/icon/Icon'

interface AgentLook {
  label: string
  icon: IconName
}

const LOOKS: Record<string, AgentLook> = {
  claude: { label: 'Claude Code', icon: 'claude' },
  muse: { label: 'Muse Code', icon: 'muse' },
  codex: { label: 'Codex', icon: 'codex' },
}

// An agent the backend lists that the page has no look for is still drawn, by its id.
export const agentLookOf = (id: string): AgentLook => LOOKS[id] ?? { label: id, icon: 'terminal' }
