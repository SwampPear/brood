'use client'

import { useState } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { TerminalWatch } from '@/components/terminal/TerminalWatch'
import type { AutomationRun } from '@/types/Automation'
import { cx } from '@/utils/core/Cx'
import { hasOpenQuestion } from '@/utils/inbox/Inbox'

interface AutomationTerminalAgentsProps {
  latestRun: AutomationRun | null
}

const TAB =
  'flex h-row min-w-0 max-w-44 cursor-default items-center gap-[0.35rem] rounded-sm px-[0.4rem] text-xs font-semibold text-ink/60 hover:bg-ink/6 hover:text-ink aria-selected:bg-ink/6 aria-selected:text-ink'

// The agents of an automation's latest run, one tab a step, each shown as it works and none typed into. The step going is on show until a tab is chosen.
export function AutomationTerminalAgents({ latestRun }: AutomationTerminalAgentsProps) {
  const [chosen, setChosen] = useState<string | null>(null)
  const steps = latestRun?.steps.filter((step) => step.session) ?? []
  const shown = steps.find((step) => step.session === chosen) ?? steps.findLast((step) => step.outcome === 'running') ?? steps.at(-1)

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
                key={step.session}
                type="button"
                role="tab"
                aria-selected={step === shown}
                className={TAB}
                onClick={() => setChosen(step.session ?? null)}
              >
                <Icon name="terminal" size={12} className="shrink-0" />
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
          {shown?.chose && (
            <p className="shrink-0 border-b border-ink/10 px-inset py-[0.4rem] text-xs text-ink/70" aria-label={`${shown.node} chose`}>
              Continues with {shown.chose.join(', ')}
            </p>
          )}
          {steps.map((step) => (
            <TerminalWatch key={step.session} session={step.session ?? ''} label={`${step.node} terminal agent`} active={step === shown} />
          ))}
        </>
      )}
    </div>
  )
}
