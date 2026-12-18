import { describe, expect, it } from 'vitest'
import type { AutomationRun, StepRun } from '@/types/Automation'
import { atOf, dueRunsOf, followingView, MAX_MS_PER_PX, segmentsOf, ticksOf, xOf, zoomedView } from '@/utils/automations/Timeline'

const MINUTE = 60_000

const step = (node: string, startedAt: number | null, endedAt: number | null, outcome: StepRun['outcome']): StepRun => ({
  node,
  session: null,
  startedAt,
  endedAt,
  outcome,
  error: null,
  note: null,
})

const run = (startedAt: number, endedAt: number | null, steps: StepRun[]): AutomationRun => ({
  automation: 'nightly',
  id: 'one',
  startedAt,
  endedAt,
  outcome: endedAt === null ? 'running' : 'ended',
  startedBy: null,
  steps,
})

describe('the timeline', () => {
  it('turns time into pixels and back', () => {
    const view = { start: 1_000, msPerPx: 100 }
    expect(xOf(view, 6_000)).toBe(50)
    expect(atOf(view, 50)).toBe(6_000)
  })

  it('keeps now at four fifths of the width while it follows', () => {
    const view = followingView(100_000, 500, 100)
    expect(xOf(view, 100_000)).toBe(400)
  })

  it('zooms about the pointer, keeping the moment under it, and no further than its limits', () => {
    const view = { start: 0, msPerPx: 1_000 }
    const zoomed = zoomedView(view, 2, 100)
    expect(zoomed.msPerPx).toBe(2_000)
    expect(atOf(zoomed, 100)).toBe(atOf(view, 100))
    expect(zoomedView(view, 1e6, 0).msPerPx).toBe(MAX_MS_PER_PX)
  })

  it('marks the ruler on whole steps of local time with room for each label', () => {
    const start = new Date(2026, 0, 1, 9, 7).getTime()
    const ticks = ticksOf({ start, msPerPx: MINUTE / 10 }, 1_000)
    const gap = ticks[1].at - ticks[0].at
    expect(gap).toBe(15 * MINUTE)
    expect(new Date(ticks[0].at).getMinutes()).toBe(15)
    expect(ticks.every((tick) => tick.at >= start)).toBe(true)
  })

  it('splits a run by the steps that started, in order, and a step going reaches now', () => {
    const going = run(0, null, [step('fix', 50, null, 'running'), step('review', 10, 50, 'ended'), step('ship', null, null, 'pending')])
    expect(segmentsOf(going, 90)).toEqual([
      { node: 'review', from: 10, to: 50, outcome: 'ended' },
      { node: 'fix', from: 50, to: 90, outcome: 'running' },
    ])
  })

  it('lays out the runs a schedule will start, from when it is next due, no closer than a minute apart', () => {
    expect(dueRunsOf({ nextDueAt: 0, everyMs: 30 * MINUTE }, 70 * MINUTE)).toEqual([0, 30 * MINUTE, 60 * MINUTE])
    expect(dueRunsOf({ nextDueAt: 0, everyMs: 0 }, 2 * MINUTE)).toEqual([0, MINUTE, 2 * MINUTE])
    expect(dueRunsOf({ nextDueAt: 10, everyMs: MINUTE }, 5)).toEqual([])
  })
})
