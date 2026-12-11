'use client'

import { Failure } from '@/components/core/form/Failure'
import { useAgents } from '@/hooks/agents/useAgents'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Agent } from '@/types/Agent'
import { isAgentNameTaken } from '@/utils/agents/AgentNames'
import { AgentForm } from './AgentForm'

const PAGE = 'flex min-h-0 flex-1 flex-col gap-4 overflow-auto px-6 pt-12 pb-24 text-xs text-ink'

interface AgentViewProps {
  project: string
  name: string
  drop: () => void
}

// The server answers for the project open, so a tab kept for another project shows nothing until its project is open again, and then mounts afresh: nothing drafted or read for one project is shown, or saved, as another's.
export function AgentView({ project, name, drop }: AgentViewProps) {
  const workspace = useWorkspace()
  if (workspace.active?.name !== project) return null
  return <ProjectAgent key={project} project={project} name={name} drop={drop} />
}

// An agent with no file yet is a draft, made by naming it, until it is saved.
function ProjectAgent({ project, name, drop }: AgentViewProps) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const agents = useAgents(project, workspace.agentsHeard)
  const saved = agents.agents.find((one) => one.name === name)
  const agent: Agent = saved ?? {
    name,
    terminalAgent: workspace.terminalAgents[0]?.id ?? 'claude',
    instructions: '',
  }

  return (
    <div className={PAGE}>
      <div className="mx-auto flex w-full max-w-[36rem] flex-col gap-5">
        <Failure message={agents.failure} />
        {agents.loaded && (
          <AgentForm
            agent={agent}
            saved={saved !== undefined}
            runs={agents.runs.filter((run) => run.agent === name)}
            onSave={saved === undefined ? agents.create : agents.save}
            onRename={async (to) => {
              const others = [
                ...agents.agents.map((one) => one.name),
                ...tabs.tabs.flatMap((tab) => (tab.kind === 'agent' ? [tab.name] : [])),
              ].filter((one) => one !== name)
              if (isAgentNameTaken(others, to)) return `${to} is taken.`
              const refusal = saved === undefined ? null : await agents.rename(name, to)
              if (refusal === null) tabs.renameAgent(name, to)
              return refusal
            }}
            onRun={agents.run}
            onStop={agents.stop}
            onDelete={async () => {
              const refusal = saved === undefined ? null : await agents.remove(name)
              if (refusal === null) drop()
              return refusal
            }}
          />
        )}
      </div>
    </div>
  )
}
