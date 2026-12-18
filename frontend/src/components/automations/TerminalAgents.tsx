'use client'

import { useEffect, useState } from 'react'
import { Failure } from '@/components/form/Failure'
import { Icon } from '@/components/icon/Icon'
import { TerminalView } from '@/components/terminal/TerminalView'
import type { AutomationRun, StepOutcome, StepRun } from '@/types/Automation'
import { PROJECT_ROOT } from '@/types/Tree'

interface TerminalAgentsProps {
  project: string
  run: AutomationRun | null // The one watched.
  askedStep?: { step: string; at: number } | null // A step chosen outside, put on show each time it is asked for, at a new `at`.
  shown: boolean // Whether the page is on show, so the terminal on show can have the keyboard.
}

const TAB =
  'flex h-row min-w-0 max-w-44 cursor-default items-center gap-[0.35rem] rounded-sm px-[0.4rem] text-xs font-semibold text-fg/60 hover:bg-fg/6 hover:text-fg aria-selected:bg-fg/6 aria-selected:text-fg'

const DOT_LOOKS: Partial<Record<StepOutcome, string>> = {
  running: 'bg-amber-400',
  failed: 'bg-danger',
  'timed out': 'bg-danger',
}

const isDecision = (step: StepRun) => step.chose !== null && step.chose !== undefined

const startOf = (step: StepRun) => step.startedAt ?? Infinity

// What a step was told and did: why it failed, what it handed on, and, for a decision, which steps it chose with their part of the notes.
function StepAccount({ step }: { step: StepRun }) {
  const { node, error, note, chose } = step
  if (!error && !note && !chose) return null
  return (
    <div className="flex max-h-2/5 shrink-0 flex-col gap-2 overflow-y-auto border-b border-fg/10 px-inset py-2">
      <Failure message={error} />
      {note && (
        <p className="m-0 whitespace-pre-wrap text-fg/70" aria-label={`${node} handed off`}>
          {note}
        </p>
      )}
      {chose?.length === 0 && <p className="m-0 text-fg-faint">It chose no step after it.</p>}
      {chose?.map(({ step: next, handed }) => (
        <div key={next} className="flex flex-col gap-label" role="group" aria-label={`Chose ${next}`}>
          <span className="font-semibold">Chose {next}</span>
          {handed.map((handoff, index) => (
            <p key={index} className="m-0 whitespace-pre-wrap text-fg/70">
              <span className="text-fg-faint">From {handoff.step}: </span>
              {handoff.note}
            </p>
          ))}
        </div>
      ))}
    </div>
  )
}

// The agents of an automation's run, a tab for each step that has started, each terminal shown as it works. The step going is on show until a tab is chosen.
export function TerminalAgents({ project, run, askedStep = null, shown }: TerminalAgentsProps) {
  const [chosen, setChosen] = useState<string | null>(askedStep?.step ?? null)
  useEffect(() => {
    if (askedStep) setChosen(askedStep.step)
  }, [askedStep?.step, askedStep?.at])
  const steps = (run?.steps ?? []).filter((step) => step.startedAt !== null).sort((one, other) => startOf(one) - startOf(other))
  const onShow = steps.find((step) => step.node === chosen) ?? steps.findLast((step) => step.outcome === 'running') ?? steps.at(-1)

  return (
    <div className="flex min-h-0 flex-1 flex-col overflow-hidden rounded-md border border-border" role="region" aria-label="Terminal Agents">
      {onShow === undefined ? (
        <p className="m-auto text-fg-faint">No terminal agent has started work yet.</p>
      ) : (
        <>
          <div className="flex min-w-0 shrink-0 items-center gap-1 overflow-x-auto px-inset pt-inset" role="tablist" aria-label="Terminal Agents">
            {steps.map((step) => (
              <button key={step.node} type="button" role="tab" aria-selected={step === onShow} className={TAB} onClick={() => setChosen(step.node)}>
                <Icon name={isDecision(step) ? 'branch' : 'terminal'} size={12} className="shrink-0" />
                <span className="min-w-0 truncate">{step.node}</span>
                <span className={`size-1.5 shrink-0 rounded-full ${DOT_LOOKS[step.outcome] ?? 'bg-fg/25'}`} aria-hidden />
              </button>
            ))}
          </div>
          <StepAccount step={onShow} />
          {steps.map(
            (step) =>
              step.session && (
                <div
                  key={step.session}
                  className="flex min-h-0 flex-1 flex-col"
                  role="tabpanel"
                  aria-label={`${step.node} terminal agent`}
                  hidden={step !== onShow}
                >
                  <TerminalView
                    session={step.session}
                    project={project}
                    root={PROJECT_ROOT}
                    resumeOnly
                    focused={shown && step === onShow}
                    onExit={() => {}}
                  />
                </div>
              ),
          )}
        </>
      )}
    </div>
  )
}
