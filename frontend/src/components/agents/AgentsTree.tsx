'use client'

import { NamedFilesTree } from '@/components/explorer/NamedFilesTree'
import { useAgents } from '@/hooks/agents/useAgents'
import { useTree } from '@/hooks/explorer/useTree'
import { AGENT_FILES } from '@/utils/agents/Agents'

export function AgentsTree() {
  const { project } = useTree()
  return project !== null && <ProjectAgentsTree project={project} />
}

// An agent deleted while it runs is stopped first, and one running is not moved.
function ProjectAgentsTree({ project }: { project: string }) {
  const { runs, stop } = useAgents(project)
  const going = runs.filter((run) => run.outcome === 'running')
  const stopRun = async (name: string) => {
    const run = going.find((one) => one.agent === name)
    if (run) await stop(run)
  }
  return <NamedFilesTree kind={AGENT_FILES} running={going.map((run) => run.agent)} stop={stopRun} />
}
