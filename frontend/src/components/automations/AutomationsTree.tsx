'use client'

import { NamedFilesTree } from '@/components/explorer/NamedFilesTree'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useTree } from '@/hooks/explorer/useTree'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'

export function AutomationsTree() {
  const { project } = useTree()
  return project !== null && <ProjectAutomationsTree project={project} />
}

// Those whose triggers do not start them are dimmed, one deleted while it runs is stopped first, and one running is not moved.
function ProjectAutomationsTree({ project }: { project: string }) {
  const { automations, runs, stop } = useAutomations(project)
  return (
    <NamedFilesTree
      kind={AUTOMATION_FILES}
      dimmed={automations.filter((one) => !one.active).map((one) => one.name)}
      running={runs.filter((run) => run.outcome === 'running').map((run) => run.automation)}
      stop={stop}
    />
  )
}
