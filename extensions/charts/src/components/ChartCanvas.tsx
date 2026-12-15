import {
  Background,
  type Connection,
  ConnectionMode,
  Controls,
  type EdgeChangeset,
  type FinalConnectionState,
  type NodeChange,
  type NodeChangeset,
  ReactFlow,
  useReactFlow,
} from '@xyflow/react'
import { type DragEvent, useEffect, useMemo, useRef, useState } from 'react'
import type { Chart, Line, Shape, ShapeKind, Side } from '@/types/Chart'
import type { ChartSettings } from '@/types/Settings'
import { bringToFront, GRID, insertLine, insertShape, removeShapes, sendToBack, updateLines, updateShapes } from '@/utils/Chart'
import { type Copied, copyOf, pasted } from '@/utils/Clipboard'
import { type LineFlowEdge, nearestSide, type ShapeFlowNode, toFlow, withEdgeChanges, withNodeChanges } from '@/utils/Flow'
import { type Guide, guidesFor } from '@/utils/Guides'
import { AlignmentGuides } from './AlignmentGuides'
import { type ChartActions, ChartActionsContext, type Editing } from './ChartActions'
import type { ChartEdits } from './ChartView'
import { LineEdge } from './LineEdge'
import { SHAPE_MIME_TYPE, ShapeLibrary } from './ShapeLibrary'
import { ShapeNode } from './ShapeNode'
import { type StyleChange, StyleBar } from './StyleBar'

interface ChartCanvasProps {
  chart: Chart
  edits: ChartEdits
  settings: ChartSettings
}

const NODE_TYPES = { shape: ShapeNode }
const EDGE_TYPES = { line: LineEdge }

const NUDGE_STEPS = { ArrowUp: [0, -1], ArrowDown: [0, 1], ArrowLeft: [-1, 0], ArrowRight: [1, 0] } as const
const SHIFT_NUDGE_STEPS = 10
const GUIDE_REACH = GRID / 2

const isTextField = (target: EventTarget | null) =>
  target instanceof HTMLElement && target.closest('input, textarea, select, [contenteditable="true"]') !== null

const isGestureFrame = (change: NodeChange<ShapeFlowNode>) =>
  (change.type === 'position' && change.dragging === true) || (change.type === 'dimensions' && change.resizing === true) || change.type === 'remove'

const nameOfEnd = (shapes: Shape[], id: string) => shapes.find((shape) => shape.id === id)?.text.trim() || id

function pointOf(event: MouseEvent | TouchEvent) {
  const at = 'changedTouches' in event ? event.changedTouches[0] : event
  return { x: at.clientX, y: at.clientY }
}

function withSelectChanges(selected: Set<string>, changes: Iterable<{ type: string; id?: string; selected?: boolean }>) {
  const next = new Set(selected)
  for (const change of changes) if (change.type === 'select' && change.id) change.selected ? next.add(change.id) : next.delete(change.id)
  return next
}

// The chart drawn with React Flow. The chart stays the one source of truth: nodes and edges are made from it on each render, and React Flow's changes are folded back into it. Selection is kept here, apart from the chart, since it is not saved.
export function ChartCanvas({ chart, edits, settings }: ChartCanvasProps) {
  const flow = useReactFlow<ShapeFlowNode, LineFlowEdge>()
  const canvas = useRef<HTMLDivElement>(null)
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set())
  const [editing, setEditing] = useState<Editing | null>(null)
  const [guides, setGuides] = useState<Guide[]>([])
  const inGesture = useRef(false)
  const clipboard = useRef<{ copied: Copied; pastes: number } | null>(null)

  const selection = useMemo(() => {
    const ids = new Set([...chart.shapes.map((shape) => shape.id), ...chart.lines.map((line) => line.id)])
    return new Set([...selectedIds].filter((id) => ids.has(id)))
  }, [chart, selectedIds])
  const selectedShapes = chart.shapes.filter((shape) => selection.has(shape.id))
  const selectedLines = chart.lines.filter((line) => selection.has(line.id))
  const onlySelectedShape = selection.size === 1 && selectedShapes.length === 1 ? selectedShapes[0].id : null

  const { nodes, edges } = useMemo(() => {
    const flowed = toFlow(chart, selection)
    const ariaLabelOf = (line: Line) => `Line from ${nameOfEnd(chart.shapes, line.from.shape)} to ${nameOfEnd(chart.shapes, line.to.shape)}`
    return { nodes: flowed.nodes, edges: flowed.edges.map((edge) => ({ ...edge, ariaLabel: edge.data ? ariaLabelOf(edge.data.line) : undefined })) }
  }, [chart, selection])

  function stepAndSelect(next: Chart, ids: string[]) {
    edits.step(next)
    setSelectedIds(new Set(ids))
  }

  function insertAt(kind: ShapeKind, at: { x: number; y: number }) {
    const next = insertShape(edits.present(), kind, at)
    stepAndSelect(next, [next.shapes[next.shapes.length - 1].id])
  }

  function insertAtCentre(kind: ShapeKind) {
    const bounds = canvas.current?.getBoundingClientRect()
    if (!bounds) return
    insertAt(kind, flow.screenToFlowPosition({ x: bounds.left + bounds.width / 2, y: bounds.top + bounds.height / 2 }))
  }

  function aligned(changes: NodeChange<ShapeFlowNode>[]): NodeChange<ShapeFlowNode>[] {
    const dragged = changes.filter((change) => change.type === 'position' && change.dragging && change.position)
    const only = dragged[0]
    const shape = only?.type === 'position' && only.position ? edits.present().shapes.find((one) => one.id === only.id) : undefined
    if (!settings.guides || dragged.length !== 1 || only.type !== 'position' || !only.position || !shape) {
      if (guides.length > 0) setGuides([])
      return changes
    }
    const others = edits.present().shapes.filter((one) => !selection.has(one.id) && one.id !== shape.id)
    const met = guidesFor({ ...only.position, width: shape.width, height: shape.height }, others, GUIDE_REACH)
    setGuides(met.guides)
    return changes.map((change) => (change === only ? { ...only, position: { x: met.x, y: met.y } } : change))
  }

  function onNodesChange(changeset: NodeChangeset<ShapeFlowNode>) {
    const changes = changeset.toArray()
    setSelectedIds((selected) => withSelectChanges(selected, changes))
    const present = edits.present()
    const next = withNodeChanges(present, aligned(changes))
    if (next === present) return
    if (inGesture.current || changes.some(isGestureFrame)) edits.frame(next)
    else edits.step(next)
  }

  function onEdgesChange(changeset: EdgeChangeset<LineFlowEdge>) {
    const changes = changeset.toArray()
    setSelectedIds((selected) => withSelectChanges(selected, changes))
    const present = edits.present()
    const next = withEdgeChanges(present, changes)
    if (next !== present) edits.frame(next)
  }

  function startGesture() {
    inGesture.current = true
  }

  function finishGesture() {
    inGesture.current = false
    setGuides([])
    edits.step(edits.present())
  }

  function joinLine(from: { shape: string; side: Side }, to: { shape: string; side: Side }) {
    if (from.shape === to.shape && from.side === to.side) return
    const next = insertLine(edits.present(), { from, to, kind: 'orthogonal', arrows: 'end', text: '', style: {} })
    stepAndSelect(next, [next.lines[next.lines.length - 1].id])
  }

  function onConnect(connection: Connection) {
    if (!connection.sourceHandle || !connection.targetHandle) return
    joinLine({ shape: connection.source, side: connection.sourceHandle as Side }, { shape: connection.target, side: connection.targetHandle as Side })
  }

  // A line dropped onto a shape's body, away from its handles, takes the side of the shape nearest the drop.
  function onConnectEnd(event: MouseEvent | TouchEvent, connection: FinalConnectionState) {
    if (connection.isValid || !connection.fromNode || !connection.fromHandle?.id) return
    const point = pointOf(event)
    const droppedOn = document.elementFromPoint(point.x, point.y)?.closest<HTMLElement>('.react-flow__node')?.dataset.id
    const shape = edits.present().shapes.find((one) => one.id === droppedOn)
    if (!shape || shape.id === connection.fromNode.id) return
    const side = nearestSide(shape, flow.screenToFlowPosition(point))
    joinLine({ shape: connection.fromNode.id, side: connection.fromHandle.id as Side }, { shape: shape.id, side })
  }

  function onDragOver(event: DragEvent) {
    if (!event.dataTransfer.types.includes(SHAPE_MIME_TYPE)) return
    event.preventDefault()
    event.dataTransfer.dropEffect = 'copy'
  }

  function onDrop(event: DragEvent) {
    const kind = event.dataTransfer.getData(SHAPE_MIME_TYPE) as ShapeKind
    if (!kind) return
    event.preventDefault()
    insertAt(kind, flow.screenToFlowPosition({ x: event.clientX, y: event.clientY }))
  }

  function restyle(change: StyleChange) {
    const present = edits.present()
    const lineStyle = { ...change.style }
    delete lineStyle.fill
    const shapes = present.shapes
      .filter((shape) => selection.has(shape.id))
      .map((shape) => ({ ...shape, style: { ...shape.style, ...change.style } }))
    const lines = present.lines
      .filter((line) => selection.has(line.id))
      .map((line) => ({ ...line, kind: change.kind ?? line.kind, arrows: change.arrows ?? line.arrows, style: { ...line.style, ...lineStyle } }))
    edits.step(updateLines(updateShapes(present, shapes), lines))
  }

  function copy() {
    if (selectedShapes.length === 0) return
    clipboard.current = { copied: copyOf(edits.present(), [...selection]), pastes: 0 }
  }

  // A cut's first paste lands where the shapes were.
  function cut() {
    if (selectedShapes.length === 0) return
    clipboard.current = { copied: copyOf(edits.present(), [...selection]), pastes: -1 }
    edits.step(removeShapes(edits.present(), [...selection]))
  }

  function paste() {
    if (clipboard.current === null) return
    clipboard.current.pastes += 1
    const { chart: next, ids } = pasted(edits.present(), clipboard.current.copied, GRID * clipboard.current.pastes)
    stepAndSelect(next, ids)
  }

  function duplicate() {
    if (selectedShapes.length === 0) return
    const { chart: next, ids } = pasted(edits.present(), copyOf(edits.present(), [...selection]), GRID)
    stepAndSelect(next, ids)
  }

  function nudge(key: keyof typeof NUDGE_STEPS, steps: number) {
    const [dx, dy] = NUDGE_STEPS[key]
    edits.step(
      updateShapes(
        edits.present(),
        selectedShapes.map((shape) => ({ ...shape, x: shape.x + dx * GRID * steps, y: shape.y + dy * GRID * steps })),
      ),
    )
  }

  const shortcuts = useRef<(event: KeyboardEvent) => void>(() => {})
  shortcuts.current = (event) => {
    if (isTextField(event.target) || editing !== null) return
    const withCommand = event.metaKey || event.ctrlKey
    const key = event.key.length === 1 ? event.key.toLowerCase() : event.key
    const ids = [...selection]
    if (withCommand && key === 'z') event.shiftKey ? edits.redo() : edits.undo()
    else if (withCommand && key === 'a') setSelectedIds(new Set([...chart.shapes, ...chart.lines].map((one) => one.id)))
    else if (withCommand && key === 'c') copy()
    else if (withCommand && key === 'x') cut()
    else if (withCommand && key === 'v') paste()
    else if (withCommand && key === 'd') duplicate()
    else if (withCommand && key === ']') edits.step(bringToFront(edits.present(), ids))
    else if (withCommand && key === '[') edits.step(sendToBack(edits.present(), ids))
    else if (!withCommand && !event.altKey && key in NUDGE_STEPS && selectedShapes.length > 0)
      nudge(key as keyof typeof NUDGE_STEPS, event.shiftKey ? SHIFT_NUDGE_STEPS : 1)
    else if (!withCommand && !event.altKey && key.length === 1 && key !== ' ' && onlySelectedShape !== null)
      setEditing({ id: onlySelectedShape, startWith: event.key })
    else return
    event.preventDefault()
    event.stopPropagation()
  }

  // Taken on the window before React Flow sees it, so a focused shape's own arrow-key move does not run as well as the nudge.
  useEffect(() => {
    const listener = (event: KeyboardEvent) => shortcuts.current(event)
    window.addEventListener('keydown', listener, true)
    return () => window.removeEventListener('keydown', listener, true)
  }, [])

  const actions: ChartActions = {
    editing,
    onlySelectedShape,
    startEditing: setEditing,
    setShapeText: (id, text) => {
      setEditing(null)
      const present = edits.present()
      const shape = present.shapes.find((one) => one.id === id)
      if (shape && shape.text !== text) edits.step(updateShapes(present, [{ ...shape, text }]))
    },
    setLineText: (id, text) => {
      setEditing(null)
      const present = edits.present()
      const line = present.lines.find((one) => one.id === id)
      if (line && line.text !== text) edits.step(updateLines(present, [{ ...line, text }]))
    },
    startGesture,
    finishGesture,
  }

  return (
    <ChartActionsContext value={actions}>
      <div className="chart">
        <div className="chart-main">
          <div className="chart-canvas" ref={canvas}>
            <ShapeLibrary onInsert={insertAtCentre} />
            {selection.size > 0 && <StyleBar shapes={selectedShapes} lines={selectedLines} onChange={restyle} />}
            <ReactFlow
              nodes={nodes}
              edges={edges}
              nodeTypes={NODE_TYPES}
              edgeTypes={EDGE_TYPES}
              connectionMode={ConnectionMode.Loose}
              snapToGrid={settings.snapToGrid}
              snapGrid={[GRID, GRID]}
              selectionOnDrag
              panOnDrag={[1, 2]}
              panOnScroll
              zoomOnPinch
              panActivationKeyCode="Space"
              multiSelectionKeyCode="Shift"
              deleteKeyCode={['Backspace', 'Delete']}
              fitView
              proOptions={{ hideAttribution: true }}
              onNodesChange={onNodesChange}
              onEdgesChange={onEdgesChange}
              onNodeDragStart={startGesture}
              onNodeDragStop={finishGesture}
              onSelectionDragStart={startGesture}
              onSelectionDragStop={finishGesture}
              onDelete={() => edits.step(edits.present())}
              onConnect={onConnect}
              onConnectEnd={onConnectEnd}
              onEdgeDoubleClick={(_, edge) => setEditing({ id: edge.id })}
              onDrop={onDrop}
              onDragOver={onDragOver}
            >
              {settings.grid && <Background gap={GRID} />}
              <Controls showInteractive={false} />
              <AlignmentGuides guides={guides} />
            </ReactFlow>
          </div>
        </div>
      </div>
    </ChartActionsContext>
  )
}
