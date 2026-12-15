'use client'

import { Failure } from '@/components/core/form/Failure'
import { useAgents } from '@/hooks/agents/useAgents'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useConnectors } from '@/hooks/connectors/useConnectors'
import { useNamedFileTab } from '@/hooks/tabs/useNamedFileTab'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { DECISION_TYPE } from '@/types/Agent'
import type { Automation } from '@/types/Automation'
import { AutomationEditor } from './AutomationEditor'

interface AutomationViewProps {
  project: string
  name: string
  drop: () => void
}

// The server answers for the project open, so a tab kept for another project shows nothing until its project is open again, and then mounts afresh.
export function AutomationView({ project, name, drop }: AutomationViewProps) {
  const workspace = useWorkspace()
  if (workspace.active?.name !== project) return null
  return <ProjectAutomation key={project} project={project} name={name} drop={drop} />
}

// An automation with no file yet is a draft, made by naming it, until it is saved.
function ProjectAutomation({ project, name, drop }: AutomationViewProps) {
  const workspace = useWorkspace()
  const automations = useAutomations(project, workspace.automationsHeard)
  const agents = useAgents(project, workspace.agentsHeard)
  const { connectors, failure: connectorsFailure } = useConnectors(workspace.automationsHeard)
  const saved = automations.automations.find((one) => one.name === name)
  const namedFileTab = useNamedFileTab({
    kind: 'automation',
    name,
    savedNames: automations.automations.map((one) => one.name),
    saved: saved !== undefined,
    renameFile: automations.rename,
    removeFile: automations.remove,
    drop,
  })
  const automation: Automation = saved ?? { name, active: false, nodes: [], notes: '' }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 px-6 pt-6 pb-6 text-xs text-ink">
      <Failure message={automations.failure ?? connectorsFailure} />
      {automations.loaded && (
        <AutomationEditor
          automation={automation}
          saved={saved !== undefined}
          latestRun={automations.runs.find((run) => run.automation === name) ?? null}
          agents={agents.agents.map((one) => one.name)}
          decisionAgents={agents.agents.filter((one) => one.type === DECISION_TYPE && !one.problem).map((one) => one.name)}
          connectors={connectors}
          onSave={saved === undefined ? automations.create : automations.save}
          onRename={namedFileTab.rename}
          onRun={automations.run}
          onStop={automations.stop}
          onDelete={namedFileTab.remove}
        />
      )}
    </div>
  )
}
