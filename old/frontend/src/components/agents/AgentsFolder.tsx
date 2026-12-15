'use client'

import { NamedFileFolder } from '@/components/layout/NamedFileFolder'
import { useAgents } from '@/hooks/agents/useAgents'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'

export function AgentsFolder({ project }: { project: string }) {
  const workspace = useWorkspace()
  const agents = useAgents(project, workspace.agentsHeard)
  return <NamedFileFolder label="Agents" newFileLabel="New Agent" icon="bolt" kind="agent" files={agents.agents} />
}
