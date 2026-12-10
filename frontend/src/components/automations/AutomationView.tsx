'use client'

import { Failure } from '@/components/core/form/Failure'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Automation, AutomationRun } from '@/types/Automation'
import { PROJECT_ROOT } from '@/types/Doc'
import { isAutomationNameTaken } from '@/utils/AutomationNames'
import { AutomationForm } from './AutomationForm'

const PAGE = 'flex min-h-0 flex-1 flex-col gap-4 overflow-auto px-6 pt-12 pb-24 text-xs text-ink'

interface AutomationViewProps {
  project: string
  name: string
  drop: () => void
}

// The server answers for the project open, so a tab kept for another project shows nothing until its project is open again, and then mounts afresh: nothing drafted or read for one project is shown, or saved, as another's.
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
  const saved = automations.automations.find((one) => one.name === name)
  const automation: Automation = saved ?? {
    name,
    active: false,
    agent: workspace.agents[0]?.id ?? 'claude',
    triggers: [],
    instructions: '',
  }

  const openRun = (run: AutomationRun) => tabs.open({ kind: 'terminal', id: run.session, agent: run.agent, root: PROJECT_ROOT })

  return (
    <div className={PAGE}>
      <div className="mx-auto flex w-full max-w-[36rem] flex-col gap-5">
        <Failure message={automations.failure} />
        {automations.loaded && (
          <AutomationForm
            automation={automation}
            saved={saved !== undefined}
            runs={automations.runs.filter((run) => run.automation === name)}
            onSave={saved === undefined ? automations.create : automations.save}
            onRename={async (to) => {
              const others = [
                ...automations.automations.map((one) => one.name),
                ...tabs.tabs.flatMap((tab) => (tab.kind === 'automation' ? [tab.name] : [])),
              ].filter((one) => one !== name)
              if (isAutomationNameTaken(others, to)) return `${to} is taken.`
              const refusal = saved === undefined ? null : await automations.rename(name, to)
              if (refusal === null) tabs.renameAutomation(name, to)
              return refusal
            }}
            onRun={automations.run}
            onDelete={async () => {
              const refusal = saved === undefined ? null : await automations.remove(name)
              if (refusal === null) drop()
              return refusal
            }}
            onOpenRun={openRun}
          />
        )}
      </div>
    </div>
  )
}
