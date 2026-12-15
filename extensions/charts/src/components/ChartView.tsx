import { ReactFlowProvider } from '@xyflow/react'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { Chart } from '@/types/Chart'
import { parseChart, serializeChart } from '@/utils/Chart'
import { commit, type History, historyOf, redo, replace, undo } from '@/utils/History'
import { ChartCanvas } from './ChartCanvas'
import type { ChartSettings } from '@/types/Settings'

interface ChartViewProps {
  text: string
  onChange: (text: string) => void
  settings: ChartSettings
}

// How the canvas changes the chart: a frame of a gesture, a finished step, or a move through the history.
export interface ChartEdits {
  present: () => Chart
  frame: (next: Chart) => void
  step: (next: Chart) => void
  undo: () => void
  redo: () => void
}

type Parsed = { chart: Chart; failure: null } | { chart: null; failure: string }

function parse(text: string): Parsed {
  try {
    return { chart: parseChart(text), failure: null }
  } catch (error) {
    return { chart: null, failure: `${(error as Error).message} It is left as it is on disk.` }
  }
}

const EMPTY_CHART: Chart = { version: 1, shapes: [], lines: [] }

export function ChartView({ text, onChange, settings }: ChartViewProps) {
  const parsed = useMemo(() => parse(text), [text])
  const [history, setHistory] = useState(() => historyOf(parsed.chart ?? EMPTY_CHART))
  const historyNow = useRef(history)
  const gestureBase = useRef<Chart | null>(null)
  const lastWritten = useRef<string>(text)
  // The chart as it stands on disk, in the form it would be written, so an unchanged chart is never written, an empty file included.
  const onDisk = useRef(serializeChart(parsed.chart ?? EMPTY_CHART))

  function show(next: History<Chart>) {
    historyNow.current = next
    setHistory(next)
  }

  // A write from outside starts a fresh history, since undoing past it would bring back what the other writer removed. Our own write coming back is not one.
  useEffect(() => {
    if (text === lastWritten.current || parsed.chart === null) return
    lastWritten.current = text
    gestureBase.current = null
    onDisk.current = serializeChart(parsed.chart)
    show(historyOf(parsed.chart))
  }, [text, parsed])

  if (parsed.chart === null) {
    return (
      <p className="failure" role="alert">
        {parsed.failure}
      </p>
    )
  }

  function save(chart: Chart) {
    const serialized = serializeChart(chart)
    if (serialized === onDisk.current) return
    onDisk.current = serialized
    lastWritten.current = serialized
    onChange(serialized)
  }

  const edits: ChartEdits = {
    present: () => historyNow.current.present,
    frame: (next) => {
      gestureBase.current ??= historyNow.current.present
      show(replace(historyNow.current, next))
    },
    step: (next) => {
      const base = gestureBase.current ?? historyNow.current.present
      gestureBase.current = null
      const unchanged = serializeChart(next) === serializeChart(base)
      show(unchanged ? replace(historyNow.current, next) : commit(replace(historyNow.current, base), next))
      save(next)
    },
    undo: () => {
      if (gestureBase.current !== null) return
      show(undo(historyNow.current))
      save(historyNow.current.present)
    },
    redo: () => {
      if (gestureBase.current !== null) return
      show(redo(historyNow.current))
      save(historyNow.current.present)
    },
  }

  return (
    <ReactFlowProvider>
      <ChartCanvas chart={history.present} edits={edits} settings={settings} />
    </ReactFlowProvider>
  )
}
