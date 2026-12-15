'use client'

import { useState } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { TerminalWatch } from '@/components/terminal/TerminalWatch'
import type { AutomationRun, StepRun } from '@/types/Automation'
import { cx } from '@/utils/core/Cx'
import { hasOpenQuestion } from '@/utils/inbox/Inbox'
import { AutomationDecision } from './AutomationDecision'

interface AutomationTerminalAgentsProps {
  latestRun: AutomationRun | null
  // The steps whose agent is a decision, which have no shell to watch.
  decisionSteps: string[]
}

const TAB =
  'flex h-row min-w-0 max-w-44 cursor-default items-center gap-[0.35rem] rounded-sm px-[0.4rem] text-xs font-semibold text-ink/60 hover:bg-ink/6 hover:text-ink aria-selected:bg-ink/6 aria-selected:text-ink'

// The agents of an automation's latest run, one tab a step, each shown as it works and none typed into; a decision's tab shows what it chose. The step going is on show until a tab is chosen.
export function AutomationTerminalAgents({ latestRun, decisionSteps }: AutomationTerminalAgentsProps) {
  const [chosen, setChosen] = useState<string | null>(null)
  const decides = (step: StepRun) => !step.session && (step.chose !== undefined || decisionSteps.includes(step.node))
  const tabIdOf = (step: StepRun) => step.session || `${latestRun?.id} ${step.node}`
  const steps = latestRun?.steps.filter((step) => step.session || (decides(step) && step.startedAt)) ?? []
  const shown = steps.find((step) => tabIdOf(step) === chosen) ?? steps.findLast((step) => step.outcome === 'running') ?? steps.at(-1)

  return (
    <div className="flex min-w-0 flex-1 flex-col overflow-hidden " aria-label="Terminal Agents" role="region">
      {steps.length === 0 ? (
        <p className="m-auto text-ink-faint">No terminal agent has started work yet.</p>
      ) : (
        <>
          <div
            className="flex min-w-0 shrink-0 items-center gap-gutter overflow-x-auto px-inset pt-inset"
            role="tablist"
            aria-label="Terminal Agents"
          >
            {steps.map((step) => (
              <button
                key={tabIdOf(step)}
                type="button"
                role="tab"
                aria-selected={step === shown}
                className={TAB}
                onClick={() => setChosen(tabIdOf(step))}
              >
                <Icon name={decides(step) ? 'branch' : 'terminal'} size={12} className="shrink-0" />
                <span className="min-w-0 truncate">{step.node}</span>
                <span
                  className={cx(
                    'size-1.5 shrink-0 rounded-full',
                    step.outcome !== 'running' ? 'bg-ink/25' : hasOpenQuestion(step) ? 'bg-danger' : 'bg-opal-gold',
                  )}
                  aria-hidden
                />
              </button>
            ))}
          </div>
          {shown?.note && (
            <p
              className="shrink-0 border-b border-ink/10 px-inset py-[0.4rem] text-xs whitespace-pre-wrap text-ink/70"
              aria-label={`${shown.node} handed off`}
            >
              {shown.note}
            </p>
          )}
          {steps.map(
            (step) =>
              step.session && (
                <TerminalWatch key={step.session} session={step.session} label={`${step.node} terminal agent`} active={step === shown} />
              ),
          )}
          {shown && decides(shown) && <AutomationDecision step={shown} />}
        </>
      )}
    </div>
  )
}
