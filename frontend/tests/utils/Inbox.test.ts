import { describe, expect, it } from 'vitest'
import type { ProcedureRun, StepRun } from '@/types/Procedure'
import { inboxItemsOf } from '@/utils/Inbox'

const step = (node: string, more: Partial<StepRun> = {}): StepRun => ({
  node,
  session: `automation-${node}`,
  startedAt: '2026-01-01T09:00:00Z',
  endedAt: null,
  outcome: 'running',
  ...more,
})

const run = (procedure: string, steps: StepRun[], outcome: ProcedureRun['outcome'] = 'running'): ProcedureRun => ({
  procedure,
  id: `procedure-${procedure}`,
  event: { kind: 'manual' },
  startedAt: '2026-01-01T09:00:00Z',
  endedAt: null,
  outcome,
  steps,
})

describe('the inbox', () => {
  it('holds each step going whose agent asked and has no answer yet', () => {
    const runs = [
      run('nightly', [
        step('asked', { question: 'Drop the old table?' }),
        step('answered', { question: 'Which branch?', answer: 'main' }),
        step('working'),
        step('ended', { question: 'Too late?', outcome: 'ended' }),
        step('not started', { question: 'No shell?', session: undefined, outcome: 'pending' }),
      ]),
    ]
    expect(inboxItemsOf(runs, {})).toEqual([{ procedure: 'nightly', node: 'asked', session: 'automation-asked', question: 'Drop the old table?' }])
  })

  it('holds a step whose terminal calls for the person with no question asked, after those that asked', () => {
    const runs = [run('nightly', [step('stopped')]), run('weekly', [step('asked', { question: 'Ship it?' })])]
    expect(inboxItemsOf(runs, { 'automation-stopped': 'waiting' }).map((item) => [item.node, item.question])).toEqual([
      ['asked', 'Ship it?'],
      ['stopped', null],
    ])
  })

  it('passes over a run that is over, whatever its steps were left saying', () => {
    const runs = [run('nightly', [step('asked', { question: 'Drop the old table?' })], 'interrupted')]
    expect(inboxItemsOf(runs, { 'automation-asked': 'waiting' })).toEqual([])
  })
})
