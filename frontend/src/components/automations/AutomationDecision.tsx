import { Failure } from '@/components/core/form/Failure'
import type { StepRun } from '@/types/Automation'

interface AutomationDecisionProps {
  step: StepRun
}

// What a decision step decided: each step the run goes on to, with the notes that step was handed, or why it could not decide.
export function AutomationDecision({ step }: AutomationDecisionProps) {
  const chose = step.chose ?? []
  return (
    <div
      className="flex min-h-0 flex-1 flex-col gap-3 overflow-y-auto px-inset py-3 text-xs text-ink"
      role="tabpanel"
      aria-label={`${step.node} decision`}
    >
      <Failure message={step.error ?? null} />
      {step.outcome === 'running' && <p className="text-ink-faint">Deciding which steps continue…</p>}
      {step.outcome === 'ended' && chose.length === 0 && <p className="text-ink-faint">No step after it continues.</p>}
      {step.outcome === 'interrupted' && !step.error && <p className="text-ink-faint">It was interrupted before it decided.</p>}
      {chose.map((next) => (
        <section key={next} className="flex flex-col gap-1" aria-label={`Continues with ${next}`}>
          <h3 className="font-semibold">Continues with {next}</h3>
          {(step.handed?.[next] ?? []).map((handoff, index) => (
            <p key={index} className="whitespace-pre-wrap text-ink/70">
              <span className="text-ink-faint">From {handoff.step}: </span>
              {handoff.note}
            </p>
          ))}
        </section>
      ))}
    </div>
  )
}
