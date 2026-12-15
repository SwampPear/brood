'use client'

import { ToolButton } from '@/components/core/ToolButton'
import { Failure } from '@/components/form/Failure'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { AutomationRun, StepRun } from '@/types/Automation'
import { runSummary } from '@/utils/agents/Agents'

const startOf = (step: StepRun) => step.startedAt ?? Infinity

// How an automation's last run went, and each of its steps in the order they started.
export function LastRun({ run }: { run: AutomationRun }) {
  const tabs = useTabs()
  const steps = [...run.steps].sort((one, other) => (startOf(one) === startOf(other) ? 0 : startOf(one) - startOf(other)))
  return (
    <section className="flex flex-col gap-3" aria-label="Last run">
      <span className="text-fg-faint">
        {runSummary(run)}
        {run.startedBy && `, by ${run.startedBy}`}
      </span>
      <ul className="m-0 flex list-none flex-col gap-3 p-0">
        {steps.map(({ node, outcome, session, error, note }) => (
          <li key={node} className="flex flex-col gap-label" aria-label={`Step ${node}`}>
            <span className="flex min-h-5 items-center gap-2">
              <span className="font-medium">{node}</span>
              <span className="text-fg-faint">{outcome}</span>
              {outcome === 'running' && session && (
                <ToolButton icon="terminal" label={`Open terminal of ${node}`} onClick={() => tabs.watchShell(session, node)} />
              )}
            </span>
            <Failure message={error} />
            {note && <p className="m-0 whitespace-pre-wrap">{note}</p>}
          </li>
        ))}
      </ul>
    </section>
  )
}
