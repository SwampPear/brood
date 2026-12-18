import type { AutomationRun, StepOutcome } from '@/types/Automation'

const MINUTE = 60_000
const HOUR = 60 * MINUTE
const DAY = 24 * HOUR
const TICK_STEPS = [MINUTE, 5 * MINUTE, 15 * MINUTE, 30 * MINUTE, HOUR, 3 * HOUR, 6 * HOUR, 12 * HOUR, DAY]
const MIN_TICK_GAP_PX = 90
const MOST_FUTURE_RUNS = 200

export const MIN_MS_PER_PX = 250
export const MAX_MS_PER_PX = 10 * MINUTE

// What part of time the timeline shows: the moment at its left edge, and how much time a pixel spans.
export interface TimeView {
  start: number
  msPerPx: number
}

export interface Tick {
  at: number
  label: string
}

// A step's part of its run's region, from when it started to when it ended, or to now while it goes.
export interface Segment {
  node: string
  from: number
  to: number
  outcome: StepOutcome
}

export const xOf = (view: TimeView, at: number) => (at - view.start) / view.msPerPx

export const atOf = (view: TimeView, x: number) => view.start + x * view.msPerPx

// The view with now at `share` of its width from the left, as a DAW's playhead is kept in sight while it plays.
export const followingView = (now: number, width: number, msPerPx: number, share = 0.8): TimeView => ({
  start: now - width * share * msPerPx,
  msPerPx,
})

// Zoomed by `factor` about the pixel `anchorX`, which keeps the moment under it; a factor over 1 zooms out.
export function zoomedView(view: TimeView, factor: number, anchorX: number): TimeView {
  const msPerPx = Math.min(MAX_MS_PER_PX, Math.max(MIN_MS_PER_PX, view.msPerPx * factor))
  return { start: atOf(view, anchorX) - anchorX * msPerPx, msPerPx }
}

const offsetOf = (at: number) => -new Date(at).getTimezoneOffset() * MINUTE

function labelOf(at: number, step: number): string {
  const date = new Date(at)
  if (step >= DAY) return date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })
  const time = date.toLocaleTimeString(undefined, { hour: 'numeric', minute: '2-digit' })
  return date.getHours() === 0 && date.getMinutes() === 0 ? `${date.toLocaleDateString(undefined, { month: 'short', day: 'numeric' })} ${time}` : time
}

// The ruler's marks across `width` pixels: the smallest step of local time that leaves room for a label between marks.
export function ticksOf(view: TimeView, width: number): Tick[] {
  const step = TICK_STEPS.find((one) => one / view.msPerPx >= MIN_TICK_GAP_PX) ?? DAY
  const end = atOf(view, width)
  const offset = offsetOf(view.start)
  const ticks: Tick[] = []
  for (let at = Math.ceil((view.start + offset) / step) * step - offset; at <= end; at += step) ticks.push({ at, label: labelOf(at, step) })
  return ticks
}

export const runEndOf = (run: AutomationRun, now: number) => run.endedAt ?? now

// The steps of a run that started, in the order they did.
export function segmentsOf(run: AutomationRun, now: number): Segment[] {
  return run.steps
    .filter((step) => step.startedAt !== null)
    .map((step) => ({ node: step.node, from: step.startedAt!, to: step.endedAt ?? runEndOf(run, now), outcome: step.outcome }))
    .sort((one, other) => one.from - other.from)
}

// When a schedule of `everyMs` starts its automation next, and after, up to `until`. The daemon counts from the last run a schedule or a person started, and one that never ran is due at once.
export function nextRunsOf(everyMs: number, lastStartedAt: number | null, now: number, until: number): number[] {
  const runs: number[] = []
  for (let at = lastStartedAt === null ? now : Math.max(now, lastStartedAt + everyMs); at <= until && runs.length < MOST_FUTURE_RUNS; at += everyMs)
    runs.push(at)
  return runs
}
