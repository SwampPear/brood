'use client'

import { Failure } from '@/components/core/form/Failure'
import { useAgents } from '@/hooks/agents/useAgents'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Automation } from '@/types/Automation'
import { isAgentNameTaken } from '@/utils/agents/AgentNames'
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
  const tabs = useTabs()
  const automations = useAutomations(project, workspace.automationsHeard)
  const agents = useAgents(project, workspace.agentsHeard)
  const saved = automations.automations.find((one) => one.name === name)
  const automation: Automation = saved ?? { name, active: false, nodes: [], notes: '' }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 px-6 pt-6 pb-6 text-xs text-ink">
      <Failure message={automations.failure} />
      {automations.loaded && (
        <AutomationEditor
          automation={automation}
          saved={saved !== undefined}
          latestRun={automations.runs.find((run) => run.automation === name) ?? null}
          agents={agents.agents.map((one) => one.name)}
          onSave={saved === undefined ? automations.create : automations.save}
          onRename={async (to) => {
            const others = [
              ...automations.automations.map((one) => one.name),
              ...tabs.tabs.flatMap((tab) => (tab.kind === 'automation' ? [tab.name] : [])),
            ].filter((one) => one !== name)
            if (isAgentNameTaken(others, to)) return `${to} is taken.`
            const refusal = saved === undefined ? null : await automations.rename(name, to)
            if (refusal === null) tabs.renameAutomation(name, to)
            return refusal
          }}
          onRun={automations.run}
          onStop={automations.stop}
          onDelete={async () => {
            const refusal = saved === undefined ? null : await automations.remove(name)
            if (refusal === null) drop()
            return refusal
          }}
        />
      )}
    </div>
  )
}
