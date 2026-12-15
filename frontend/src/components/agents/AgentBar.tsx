'use client'

import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { useAgents } from '@/hooks/agents/useAgents'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useTabs } from '@/hooks/tabs/useTabs'
import { runSummary } from '@/utils/agents/Agents'

interface AgentBarProps {
  project: string
  name: string
}

// Over an agent's file: running it, what is wrong with it, and how its last run went.
export function AgentBar({ project, name }: AgentBarProps) {
  const { agents, runs, error, run, stop } = useAgents(project)
  const tabs = useTabs()
  const { failure, busy, attempt } = useAttempt()
  const agent = agents.find((one) => one.name === name)
  const last = runs.find((one) => one.agent === name)
  const going = last?.outcome === 'running' ? last : null

  return (
    <section className="flex flex-col gap-1 border-b border-fg/10 px-3 py-2 text-xs text-fg" aria-label={`Agent ${name}`}>
      <div className="flex items-center gap-3">
        {going ? (
          <>
            <Button onClick={() => stop(going)}>Stop</Button>
            <Button onClick={() => tabs.watchShell(going.session, name)}>Open terminal</Button>
          </>
        ) : (
          <Button disabled={busy || !agent || agent.problem !== null} onClick={() => void attempt(() => run(name))}>
            Run
          </Button>
        )}
        {last && <span className="text-fg-faint">{runSummary(last)}</span>}
      </div>
      <Failure message={failure ?? error ?? agent?.problem ?? last?.error ?? null} />
      {last?.note && <p className="m-0 max-h-32 overflow-y-auto whitespace-pre-wrap">{last.note}</p>}
    </section>
  )
}
