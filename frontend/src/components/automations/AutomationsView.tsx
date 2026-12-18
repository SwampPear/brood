'use client'

import { useEffect, useRef, useState, type ReactNode } from 'react'
import { ToolButton } from '@/components/core/ToolButton'
import { Failure } from '@/components/form/Failure'
import { Switch } from '@/components/form/Switch'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useNow } from '@/hooks/core/useNow'
import { useParentSize } from '@/hooks/core/useParentSize'
import { flushOpenDoc } from '@/hooks/doc/useDocText'
import { useNewNamedFile } from '@/hooks/explorer/useNewNamedFile'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { Automation, AutomationRun, StepOutcome } from '@/types/Automation'
import { PROJECT_ROOT } from '@/types/Tree'
import { runSummary } from '@/utils/agents/Agents'
import { withActive } from '@/utils/automations/AutomationFile'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import {
  atOf,
  dueRunsOf,
  followingView,
  runEndOf,
  segmentsOf,
  ticksOf,
  xOf,
  zoomedView,
  type Segment,
  type Tick,
  type TimeView,
} from '@/utils/automations/Timeline'
import { basename } from '@/utils/core/Path'
import { readDoc, writeDoc } from '@/utils/doc/Docs'
import { namedPathOf } from '@/utils/explorer/NamedFiles'
import { TerminalAgents } from './TerminalAgents'

const START_MS_PER_PX = 6_000 // An hour across 600 pixels.
const MIN_REGION_PX = 4
const MIN_LABEL_PX = 36

const OUTCOME_LOOKS: Record<StepOutcome, string> = {
  running: 'border-amber-400/70 bg-amber-400/20',
  ended: 'border-accent/60 bg-accent/20',
  failed: 'border-danger/70 bg-danger/20',
  'timed out': 'border-danger/70 bg-danger/20',
  interrupted: 'border-danger/70 bg-danger/20', // Its daemon stopped, so it stopped with it.
  pending: 'border-fg/15 bg-transparent',
  skipped: 'border-fg/15 bg-transparent',
  'not chosen': 'border-fg/15 bg-transparent',
}

// Every automation of the project on one timeline, as a DAW lays out its tracks: a track each, a region for each run split by its steps, the playhead at now, and the runs its schedules will start ahead of it. The run chosen, or else the one going, is watched under it.
export function AutomationsView({ shown }: { shown: boolean }) {
  const { project } = useTabs()
  return project === null ? null : <ProjectTimeline key={project} project={project} shown={shown} />
}

function ProjectTimeline({ project, shown }: { project: string; shown: boolean }) {
  const { automations, runs, error, stop } = useAutomations(project)
  const now = useNow(1_000, shown)
  const timeline = useRef<HTMLDivElement>(null)
  const probe = useRef<HTMLSpanElement>(null)
  const width = useParentSize(probe)?.width ?? 0
  const [msPerPx, setMsPerPx] = useState(START_MS_PER_PX)
  const [pinnedStart, setPinnedStart] = useState<number | null>(null) // The left edge once scrolled away from now; null while it follows now.
  const [choice, setChoice] = useState<{ runId: string; step: string | null; at: number } | null>(null)
  const followed = useRef<string | null>(null) // The run going that was last on show, kept on show once it ends.
  const newAutomation = useNewNamedFile(AUTOMATION_FILES)
  const view: TimeView = pinnedStart === null ? followingView(now, width, msPerPx) : { start: pinnedStart, msPerPx }
  const latestView = useRef(view)
  latestView.current = view

  // A sideways scroll moves through time and stops following now; a pinch or a scroll with Ctrl or Cmd zooms about the pointer. A wheel's own zoom of the page is kept from happening.
  useEffect(() => {
    const element = timeline.current
    if (!element) return
    const onWheel = (event: WheelEvent) => {
      const current = latestView.current
      const lanes = probe.current?.parentElement?.getBoundingClientRect()
      if (event.ctrlKey || event.metaKey) {
        event.preventDefault()
        const zoomed = zoomedView(current, Math.exp(event.deltaY * 0.01), event.clientX - (lanes?.left ?? 0))
        setMsPerPx(zoomed.msPerPx)
        setPinnedStart((pinned) => (pinned === null ? null : zoomed.start))
        return
      }
      const sideways = event.shiftKey ? event.deltaY : event.deltaX
      if (sideways === 0) return
      event.preventDefault()
      setPinnedStart(current.start + sideways * current.msPerPx)
    }
    element.addEventListener('wheel', onWheel, { passive: false })
    return () => element.removeEventListener('wheel', onWheel)
  }, [])

  const ticks = width > 0 ? ticksOf(view, width) : []
  const runGoing = runs.find((run) => run.outcome === 'running')
  if (runGoing) followed.current = runGoing.id
  const chosen = runs.find((run) => run.id === choice?.runId) ?? runGoing ?? runs.find((run) => run.id === followed.current) ?? null
  const askedStep = chosen !== null && chosen.id === choice?.runId && choice.step !== null ? { step: choice.step, at: choice.at } : null
  const nowX = xOf(view, now)

  return (
    <div className="flex min-h-0 flex-1 flex-col text-xs text-fg">
      <div className="flex h-row shrink-0 items-center gap-1 px-3 pt-2">
        <span className="font-semibold">Automations</span>
        <div className="ml-auto flex items-center gap-1">
          <ToolButton icon="plus" label="New Automation" disabled={newAutomation.busy} onClick={() => newAutomation.make()} />
        </div>
      </div>
      <Failure message={error ?? newAutomation.failure} className="px-3" />
      <div
        ref={timeline}
        className="relative mx-3 mt-2 min-h-0 flex-1 overflow-y-auto rounded-md border border-border"
        role="region"
        aria-label="Timeline"
      >
        <div className="sticky top-0 z-20 flex h-row border-b border-border bg-surface">
          <div className="w-56 shrink-0 border-r border-border" />
          <div className="relative min-w-0 flex-1 overflow-hidden" aria-label="Ruler">
            <span ref={probe} className="absolute" />
            {ticks.map((tick) => (
              <span
                key={tick.at}
                className="absolute top-0 flex h-full items-center border-l border-fg/15 pl-1 text-fg-faint"
                style={{ left: xOf(view, tick.at) }}
              >
                {tick.label}
              </span>
            ))}
            {nowX >= 0 && nowX <= width && (
              <span className="absolute bottom-0 size-2 -translate-x-1/2 rotate-45 bg-fg" style={{ left: nowX }} aria-hidden />
            )}
          </div>
        </div>
        {automations.length === 0 && <p className="p-6 text-center text-fg-faint">No automation yet: make one in the sidebar.</p>}
        <div className="relative">
          {automations.map((automation) => (
            <Track
              key={automation.name}
              automation={automation}
              runs={runs.filter((run) => run.automation === automation.name)}
              view={view}
              width={width}
              ticks={ticks}
              now={now}
              chosenId={chosen?.id ?? null}
              onChoose={(runId, step) => setChoice({ runId, step, at: Date.now() })}
            />
          ))}
          {nowX >= 0 && nowX <= width && (
            <span
              className="pointer-events-none absolute inset-y-0 z-10 w-px bg-fg/70"
              style={{ left: `calc(14rem + ${nowX}px)` }}
              aria-label="Now"
            />
          )}
        </div>
      </div>
      <Editor project={project} run={chosen} askedStep={askedStep} shown={shown} onStop={stop} />
    </div>
  )
}

interface TrackProps {
  automation: Automation
  runs: AutomationRun[] // Its own, newest first.
  view: TimeView
  width: number
  ticks: Tick[]
  now: number
  chosenId: string | null
  onChoose: (runId: string, step: string | null) => void
}

// One automation's track: its head, with its name and Active, and its lane of runs past, going and to come; under it a lane for each of its steps that runs an agent or an automation, so steps that run side by side are seen apart.
function Track({ automation, runs, view, width, ticks, now, chosenId, onChoose }: TrackProps) {
  const tabs = useTabs()
  const { name } = automation
  const toggling = useAttempt()
  const going = runs.some((run) => run.outcome === 'running')
  const end = atOf(view, width)
  const seen = runs.filter((run) => run.startedAt <= end && runEndOf(run, now) >= view.start)
  const lastLasted = runs.find((run) => run.endedAt !== null && run.outcome !== 'interrupted') // An interrupted run's end is a guess.
  const futureWidth = lastLasted ? (lastLasted.endedAt! - lastLasted.startedAt) / view.msPerPx : 0
  const stepsOf = (run: AutomationRun) => segmentsOf(run, now)
  const ranNodes = seen.flatMap((run) => stepsOf(run).map((segment) => segment.node))
  const lanes = [
    ...automation.steps.map((step) => ({ node: step.name, runs: basename(step.runs) })),
    ...[...new Set(ranNodes)].filter((node) => !automation.steps.some((step) => step.name === node)).map((node) => ({ node, runs: null })),
  ]
  const future = automation.schedule === null ? [] : dueRunsOf(automation.schedule, end)

  // Read and written at the switch, after what was typed in its tab is saved, so the switch never writes over newer text.
  const setActive = (active: boolean) =>
    void toggling.attempt(async () => {
      const path = namedPathOf(AUTOMATION_FILES, name)
      await flushOpenDoc(PROJECT_ROOT, path)
      await writeDoc(PROJECT_ROOT, path, withActive(await readDoc(PROJECT_ROOT, path), active))
    })

  return (
    <div className="flex flex-col border-b border-border" role="group" aria-label={`${name} track`}>
      <div className="flex h-9">
        <div className="flex w-56 shrink-0 items-center gap-2 border-r border-border bg-surface px-2">
          <span className={`size-1.5 shrink-0 rounded-full ${going ? 'bg-amber-400' : 'bg-fg/20'}`} aria-label={going ? 'Running' : undefined} />
          <button
            type="button"
            className={`min-w-0 truncate text-left font-semibold hover:underline ${automation.active ? '' : 'opacity-50'}`}
            onClick={() => tabs.openFile(PROJECT_ROOT, namedPathOf(AUTOMATION_FILES, name))}
          >
            {name}
          </button>
          <div className="ml-auto">
            <Switch label="" title={`${name} is active`} checked={automation.active} disabled={toggling.busy} onChange={setActive} />
          </div>
        </div>
        <Lane view={view} ticks={ticks}>
          {future.map((at) => (
            <span
              key={at}
              className="absolute inset-y-1.5 rounded-sm border border-dashed border-fg/25"
              style={{ left: xOf(view, at), width: Math.max(futureWidth, MIN_REGION_PX) }}
              title={`Due ${new Date(at).toLocaleString(undefined, { dateStyle: 'short', timeStyle: 'short' })}`}
              aria-label={`${name} due`}
            />
          ))}
          {seen.map((run) => (
            <Region key={run.id} run={run} view={view} now={now} chosen={run.id === chosenId} onChoose={() => onChoose(run.id, null)} />
          ))}
        </Lane>
      </div>
      <Failure message={toggling.failure} className="px-2 py-1" />
      {lanes.map((lane) => (
        <div key={lane.node} className="flex h-6 border-t border-border/40" role="group" aria-label={`${lane.node} step`}>
          <div className="flex w-56 shrink-0 items-center gap-1.5 border-r border-border bg-surface pr-2 pl-6 text-fg/80">
            <span className="min-w-0 truncate">{lane.node}</span>
            {lane.runs !== null && lane.runs !== lane.node && <span className="min-w-0 truncate text-fg-faint">{lane.runs}</span>}
          </div>
          <Lane view={view} ticks={ticks}>
            {seen.flatMap((run) =>
              stepsOf(run)
                .filter((segment) => segment.node === lane.node)
                .map((segment) => (
                  <StepBlock
                    key={run.id}
                    segment={segment}
                    view={view}
                    chosen={run.id === chosenId}
                    onChoose={() => onChoose(run.id, segment.node)}
                  />
                )),
            )}
          </Lane>
        </div>
      ))}
    </div>
  )
}

// A track's strip of time, with the ruler's marks run down it.
function Lane({ view, ticks, children }: { view: TimeView; ticks: Tick[]; children: ReactNode }) {
  return (
    <div className="relative min-w-0 flex-1 overflow-hidden">
      {ticks.map((tick) => (
        <span key={tick.at} className="absolute inset-y-0 border-l border-fg/6" style={{ left: xOf(view, tick.at) }} aria-hidden />
      ))}
      {children}
    </div>
  )
}

interface StepBlockProps {
  segment: Segment
  view: TimeView
  chosen: boolean // Whether its run is the one watched.
  onChoose: () => void
}

// One call of a step's agent, in one run: from when it started to when it ended, or to now while it goes.
function StepBlock({ segment, view, chosen, onChoose }: StepBlockProps) {
  const width = Math.max((segment.to - segment.from) / view.msPerPx, MIN_REGION_PX)
  return (
    <button
      type="button"
      className={`absolute inset-y-0.5 flex items-center overflow-hidden rounded-sm border ${OUTCOME_LOOKS[segment.outcome]} ${chosen ? 'ring-1 ring-fg/60' : ''}`}
      style={{ left: xOf(view, segment.from), width }}
      aria-label={`${segment.node}, ${segment.outcome}`}
      title={`${segment.node}: ${segment.outcome}`}
      onClick={onChoose}
    >
      {width >= MIN_LABEL_PX && <span className="truncate px-1 text-[0.65rem] text-fg/80">{segment.node}</span>}
    </button>
  )
}

interface RegionProps {
  run: AutomationRun
  view: TimeView
  now: number
  chosen: boolean
  onChoose: () => void
}

// A run, from its start to its end or to now; its steps are drawn in their own lanes under it.
function Region({ run, view, now, chosen, onChoose }: RegionProps) {
  const left = xOf(view, run.startedAt)
  const width = Math.max((runEndOf(run, now) - run.startedAt) / view.msPerPx, MIN_REGION_PX)
  return (
    <button
      type="button"
      className={`absolute inset-y-2 overflow-hidden rounded-sm border ${OUTCOME_LOOKS[run.outcome]} ${chosen ? 'ring-2 ring-fg/70' : ''}`}
      style={{ left, width }}
      aria-label={`${run.automation} run, ${runSummary(run)}`}
      aria-pressed={chosen}
      title={runSummary(run)}
      onClick={onChoose}
    />
  )
}

interface EditorProps {
  project: string
  run: AutomationRun | null
  askedStep: { step: string; at: number } | null // The step last clicked on the timeline, put on show each time it is clicked.
  shown: boolean
  onStop: (name: string) => Promise<unknown>
}

// Under the timeline, as a DAW's editor: the chosen run's steps, each terminal shown as it works.
function Editor({ project, run, askedStep, shown, onStop }: EditorProps) {
  const stopping = useAttempt()
  return (
    <div className="flex h-[45%] min-h-48 shrink-0 flex-col gap-2 p-3" role="region" aria-label="Run">
      {run === null ? (
        <p className="m-auto text-fg-faint">Choose a run on the timeline to watch its terminal agents.</p>
      ) : (
        <>
          <div className="flex items-center gap-2">
            <span className="font-semibold">{run.automation}</span>
            <span className="truncate text-fg-faint">
              {runSummary(run)}
              {run.startedBy && `, by ${run.startedBy}`}
            </span>
            {run.outcome === 'running' && (
              <div className="ml-auto flex">
                <ToolButton
                  icon="stop"
                  label={`Stop ${run.automation}`}
                  disabled={stopping.busy}
                  onClick={() => void stopping.attempt(() => onStop(run.automation))}
                />
              </div>
            )}
          </div>
          <Failure message={stopping.failure} />
          <TerminalAgents key={run.id} project={project} run={run} askedStep={askedStep} shown={shown} />
        </>
      )}
    </div>
  )
}
