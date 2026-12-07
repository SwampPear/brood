import type { IconName } from '@/components/core/icon/Icon'
import { AGENT_IDS, type AgentId } from '@/types/Agent'

export const AGENTS: Record<AgentId, { label: string; icon: IconName }> = {
  claude: { label: 'Claude Code', icon: 'claude' },
  muse: { label: 'Muse Code', icon: 'muse' },
  codex: { label: 'Codex', icon: 'codex' },
}

export const isAgentId = (value: unknown): value is AgentId => AGENT_IDS.includes(value as AgentId)
