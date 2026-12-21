import { Canvas } from '@canvas/Canvas'
import { useCanvasHistory } from '@canvas/useCanvasHistory'
import type { ChartSettings } from '@/types/Settings'
import { bringToFront, EMPTY_CHART, parseChart, sendToBack, serializeChart, updateLines, updateShapes } from '@/utils/Chart'
import { CHART_MODEL } from '@/utils/ChartModel'
import { toFlow } from '@/utils/Flow'
import { LineEdge } from './LineEdge'
import { SHAPE_KINDS } from './ShapeKinds'
import { ShapeNode } from './ShapeNode'
import { type StyleChange, StyleBar } from './StyleBar'

interface ChartViewProps {
  text: string
  onChange: (text: string) => void
  settings: ChartSettings
}

const NODE_TYPES = { shape: ShapeNode }
const EDGE_TYPES = { line: LineEdge }
const MENU = { label: 'Add Shape', listLabel: 'Shapes', kinds: SHAPE_KINDS }

// A chart on brood's canvas, with what is its own: the look of its shapes and lines, and which shape is in front.
export function ChartView({ text, onChange, settings }: ChartViewProps) {
  const { document: chart, failure, edits } = useCanvasHistory({ text, parse: parseChart, serialize: serializeChart, empty: EMPTY_CHART, onChange })

  if (failure !== null) {
    return (
      <p className="failure" role="alert">
        {failure} It is left as it is on disk.
      </p>
    )
  }

  function restyle(selected: Set<string>, change: StyleChange) {
    const present = edits.present()
    const lineStyle = { ...change.style }
    delete lineStyle.fill
    const shapes = present.shapes.filter((shape) => selected.has(shape.id)).map((shape) => ({ ...shape, style: { ...shape.style, ...change.style } }))
    const lines = present.lines
      .filter((line) => selected.has(line.id))
      .map((line) => ({ ...line, kind: change.kind ?? line.kind, arrows: change.arrows ?? line.arrows, style: { ...line.style, ...lineStyle } }))
    edits.step(updateLines(updateShapes(present, shapes), lines))
  }

  function onShortcut(key: string, withCommand: boolean, selected: string[]) {
    if (!withCommand || (key !== ']' && key !== '[')) return false
    edits.step(key === ']' ? bringToFront(edits.present(), selected) : sendToBack(edits.present(), selected))
    return true
  }

  return (
    <Canvas
      document={chart}
      edits={edits}
      model={CHART_MODEL}
      flowOf={toFlow}
      nodeTypes={NODE_TYPES}
      edgeTypes={EDGE_TYPES}
      menu={MENU}
      settings={settings}
      linksHaveText
      toolbar={(selected) => (
        <StyleBar
          shapes={chart.shapes.filter((shape) => selected.has(shape.id))}
          lines={chart.lines.filter((line) => selected.has(line.id))}
          onChange={(change) => restyle(selected, change)}
        />
      )}
      onShortcut={onShortcut}
    />
  )
}
