'use client'

import { Failure } from '@/components/core/form/Failure'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useProcedures } from '@/hooks/procedures/useProcedures'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Procedure } from '@/types/Procedure'
import { isAutomationNameTaken } from '@/utils/AutomationNames'
import { ProcedureEditor } from './ProcedureEditor'

interface ProcedureViewProps {
  project: string
  name: string
  drop: () => void
}

// The server answers for the project open, so a tab kept for another project shows nothing until its project is open again, and then mounts afresh.
export function ProcedureView({ project, name, drop }: ProcedureViewProps) {
  const workspace = useWorkspace()
  if (workspace.active?.name !== project) return null
  return <ProjectProcedure key={project} project={project} name={name} drop={drop} />
}

// A procedure with no file yet is a draft, made by naming it, until it is saved.
function ProjectProcedure({ project, name, drop }: ProcedureViewProps) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const procedures = useProcedures(project, workspace.proceduresHeard)
  const automations = useAutomations(project, workspace.automationsHeard)
  const saved = procedures.procedures.find((one) => one.name === name)
  const procedure: Procedure = saved ?? { name, active: false, nodes: [], notes: '' }

  return (
    <div className="flex min-h-0 flex-1 flex-col gap-3 px-6 pt-6 pb-6 text-xs text-ink">
      <Failure message={procedures.failure} />
      {procedures.loaded && (
        <ProcedureEditor
          procedure={procedure}
          saved={saved !== undefined}
          latestRun={procedures.runs.find((run) => run.procedure === name) ?? null}
          automations={automations.automations.map((one) => one.name)}
          onSave={saved === undefined ? procedures.create : procedures.save}
          onRename={async (to) => {
            const others = [
              ...procedures.procedures.map((one) => one.name),
              ...tabs.tabs.flatMap((tab) => (tab.kind === 'procedure' ? [tab.name] : [])),
            ].filter((one) => one !== name)
            if (isAutomationNameTaken(others, to)) return `${to} is taken.`
            const refusal = saved === undefined ? null : await procedures.rename(name, to)
            if (refusal === null) tabs.renameProcedure(name, to)
            return refusal
          }}
          onRun={procedures.run}
          onStop={procedures.stop}
          onDelete={async () => {
            const refusal = saved === undefined ? null : await procedures.remove(name)
            if (refusal === null) drop()
            return refusal
          }}
        />
      )}
    </div>
  )
}
