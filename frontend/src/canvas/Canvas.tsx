'use client'

import '@xyflow/react/dist/style.css'
import './canvas.css'
import {
  Background,
  type Connection,
  ConnectionMode,
  Controls,
  type Edge,
  type EdgeTypes,
  type FinalConnectionState,
  type Node,
  type NodeChange,
  type NodeChangeset,
  type NodeTypes,
  ReactFlow,
  ReactFlowProvider,
  useReactFlow,
} from '@xyflow/react'
import { type DragEvent, type ReactNode, useEffect, useMemo, useRef, useState } from 'react'
import { AlignmentGuides } from './AlignmentGuides'
import { type CanvasActions, CanvasActionsContext, type Editing } from './CanvasActions'
import { CanvasMenu, type CanvasMenuEntry, KIND_MIME_TYPE } from './CanvasMenu'
import { movesOf, nearestSide } from './Flow'
import { type Guide, guidesFor } from './Guides'
import { type CanvasModel, type Edited, GRID, type LinkEnd, type Point, type Side } from './Model'
import type { CanvasEdits } from './useCanvasHistory'
import { useFittedView } from './useFittedView'

export interface CanvasSettings {
  grid: boolean // Dots behind the boxes, one step apart.
  snapToGrid: boolean
  guides: boolean // Whether a dragged box shows and snaps to what it lines up with.
}

interface CanvasProps<Document, Copied> {
  document: Document
  edits: CanvasEdits<Document>
  model: CanvasModel<Document, Copied>
  flowOf: (document: Document, selected: Set<string>) => { nodes: Node[]; edges: Edge[] }
  nodeTypes: NodeTypes // The same object on each render, as React Flow asks, and `edgeTypes` with it.
  edgeTypes: EdgeTypes
  menu: { label: string; listLabel: string; kinds: CanvasMenuEntry[] }
  settings?: CanvasSettings
  linksHaveText?: boolean // Whether a link is written on by a double click.
  mostFittedZoom?: number // How near the view comes to fit what is drawn.
  toolbar?: (selected: Set<string>) => ReactNode // Over the canvas while anything is selected.
  onShortcut?: (key: string, withCommand: boolean, selected: string[]) => boolean // Answers whether it took the key, asked before typing starts an edit.
}

const ALL_SETTINGS: CanvasSettings = { grid: true, snapToGrid: true, guides: true }

const NUDGE_STEPS = { ArrowUp: [0, -1], ArrowDown: [0, 1], ArrowLeft: [-1, 0], ArrowRight: [1, 0] } as const
const SHIFT_NUDGE_STEPS = 10
const GUIDE_REACH = GRID / 2

const isTextField = (target: EventTarget | null) =>
  target instanceof HTMLElement && target.closest('input, textarea, select, [contenteditable="true"]') !== null

const isGestureFrame = (change: NodeChange) =>
  (change.type === 'position' && change.dragging === true) || (change.type === 'dimensions' && change.resizing === true)

function pointOf(event: MouseEvent | TouchEvent): Point {
  const at = 'changedTouches' in event ? event.changedTouches[0] : event
  return { x: at.clientX, y: at.clientY }
}

function withSelectChanges(selected: Set<string>, changes: Iterable<{ type: string; id?: string; selected?: boolean }>) {
  const next = new Set(selected)
  for (const change of changes) if (change.type === 'select' && change.id) change.selected ? next.add(change.id) : next.delete(change.id)
  return next
}

function CanvasSurface<Document, Copied>({
  document: drawn,
  edits,
  model,
  flowOf,
  nodeTypes,
  edgeTypes,
  menu,
  settings = ALL_SETTINGS,
  linksHaveText = false,
  mostFittedZoom = 2,
  toolbar,
  onShortcut,
}: CanvasProps<Document, Copied>) {
  const flow = useReactFlow()
  const canvas = useRef<HTMLDivElement>(null)
  const [selectedIds, setSelectedIds] = useState<Set<string>>(new Set())
  const [editing, setEditing] = useState<Editing | null>(null)
  const [guides, setGuides] = useState<Guide[]>([])
  const [refusal, setRefusal] = useState<string | null>(null)
  const inGesture = useRef(false)
  const hasKeyboard = useRef(false)
  const clipboard = useRef<{ copied: Copied; pastes: number } | null>(null)

  const { boxes, selection } = useMemo(() => {
    const boxes = model.boxesOf(drawn)
    const ids = new Set([...boxes.map((box) => box.id), ...model.linkIdsOf(drawn)])
    return { boxes, selection: new Set([...selectedIds].filter((id) => ids.has(id))) }
  }, [drawn, model, selectedIds])
  const selectedBoxes = boxes.filter((box) => selection.has(box.id))
  const onlySelectedBox = selection.size === 1 && selectedBoxes.length === 1 ? selectedBoxes[0].id : null
  const { nodes, edges } = useMemo(() => flowOf(drawn, selection), [drawn, flowOf, selection])
  const view = useFittedView(canvas, boxes, mostFittedZoom)

  // A change the document cannot take says why until the next one that it can.
  function attempt<Result>(change: () => Result): Result | null {
    try {
      const result = change()
      setRefusal(null)
      return result
    } catch (error) {
      setRefusal((error as Error).message)
      return null
    }
  }

  function step(change: () => Document) {
    const next = attempt(change)
    if (next !== null) edits.step(next)
  }

  function stepAndSelect(change: () => Edited<Document>): Document | null {
    const edited = attempt(change)
    if (edited === null) return null
    edits.step(edited.document)
    setSelectedIds(new Set(edited.selected))
    return edited.document
  }

  function insert(kind: string, at: Point, dropped: boolean) {
    const next = stepAndSelect(() => model.withInserted(edits.present(), { kind, at, dropped, selected: onlySelectedBox }))
    if (next !== null && !dropped) view.fitAdded(model.boxesOf(next))
  }

  function insertPicked(kind: string) {
    const bounds = canvas.current?.getBoundingClientRect()
    if (!bounds) return
    insert(kind, flow.screenToFlowPosition({ x: bounds.left + bounds.width / 2, y: bounds.top + bounds.height / 2 }), false)
  }

  function aligned(changes: NodeChange[]): NodeChange[] {
    const dragged = changes.filter((change) => change.type === 'position' && change.dragging && change.position)
    const only = dragged[0]
    const boxesNow = model.boxesOf(edits.present())
    const box = only?.type === 'position' && only.position ? boxesNow.find((one) => one.id === only.id) : undefined
    if (!settings.guides || dragged.length !== 1 || only.type !== 'position' || !only.position || !box) {
      if (guides.length > 0) setGuides([])
      return changes
    }
    const others = boxesNow.filter((one) => !selection.has(one.id) && one.id !== box.id)
    const met = guidesFor({ ...only.position, width: box.width, height: box.height }, others, GUIDE_REACH)
    setGuides(met.guides)
    return changes.map((change) => (change === only ? { ...only, position: { x: met.x, y: met.y } } : change))
  }

  function onNodesChange(changeset: NodeChangeset) {
    const changes = changeset.toArray()
    setSelectedIds((selected) => withSelectChanges(selected, changes))
    const moves = movesOf(aligned(changes))
    if (moves.length === 0) return
    const next = model.withMoves(edits.present(), moves)
    if (inGesture.current || changes.some(isGestureFrame)) edits.frame(next)
    else edits.step(next)
  }

  function startGesture() {
    inGesture.current = true
  }

  function finishGesture() {
    inGesture.current = false
    setGuides([])
    edits.step(edits.present())
  }

  function link(from: LinkEnd, to: LinkEnd) {
    if (from.id === to.id && from.side === to.side) return
    stepAndSelect(() => model.withLink(edits.present(), from, to))
  }

  function onConnect(connection: Connection) {
    if (!connection.sourceHandle || !connection.targetHandle) return
    link({ id: connection.source, side: connection.sourceHandle as Side }, { id: connection.target, side: connection.targetHandle as Side })
  }

  // A line dropped onto a box's body, away from its handles, takes the side of the box nearest the drop.
  function onConnectEnd(event: MouseEvent | TouchEvent, connection: FinalConnectionState) {
    if (connection.isValid || !connection.fromNode || !connection.fromHandle?.id) return
    const point = pointOf(event)
    const droppedOn = document.elementFromPoint(point.x, point.y)?.closest<HTMLElement>('.react-flow__node')?.dataset.id
    const box = model.boxesOf(edits.present()).find((one) => one.id === droppedOn)
    if (!box || box.id === connection.fromNode.id) return
    const side = nearestSide(box, flow.screenToFlowPosition(point))
    link({ id: connection.fromNode.id, side: connection.fromHandle.id as Side }, { id: box.id, side })
  }

  function onDragOver(event: DragEvent) {
    if (!event.dataTransfer.types.includes(KIND_MIME_TYPE)) return
    event.preventDefault()
    event.dataTransfer.dropEffect = 'copy'
  }

  function onDrop(event: DragEvent) {
    const kind = event.dataTransfer.getData(KIND_MIME_TYPE)
    if (!kind) return
    event.preventDefault()
    insert(kind, flow.screenToFlowPosition({ x: event.clientX, y: event.clientY }), true)
  }

  function copy() {
    if (selectedBoxes.length === 0) return
    clipboard.current = { copied: model.copyOf(edits.present(), [...selection]), pastes: 0 }
  }

  // A cut's first paste lands where the boxes were.
  function cut() {
    if (selectedBoxes.length === 0) return
    clipboard.current = { copied: model.copyOf(edits.present(), [...selection]), pastes: -1 }
    step(() => model.without(edits.present(), [...selection]))
  }

  function paste() {
    const held = clipboard.current
    if (held === null) return
    held.pastes += 1
    stepAndSelect(() => model.withPasted(edits.present(), held.copied, GRID * held.pastes))
  }

  function duplicate() {
    if (selectedBoxes.length === 0) return
    stepAndSelect(() => model.withPasted(edits.present(), model.copyOf(edits.present(), [...selection]), GRID))
  }

  function nudge(key: keyof typeof NUDGE_STEPS, steps: number) {
    const [dx, dy] = NUDGE_STEPS[key]
    const moves = selectedBoxes.map(({ id, x, y }) => ({ id, x: x + dx * GRID * steps, y: y + dy * GRID * steps }))
    step(() => model.withMoves(edits.present(), moves))
  }

  const shortcuts = useRef<(event: KeyboardEvent) => void>(() => {})
  shortcuts.current = (event) => {
    if (!hasKeyboard.current || !canvas.current?.checkVisibility() || isTextField(event.target) || editing !== null) return
    const withCommand = event.metaKey || event.ctrlKey
    const key = event.key.length === 1 ? event.key.toLowerCase() : event.key
    const isPlain = !withCommand && !event.altKey
    if (onShortcut?.(key, withCommand, [...selection])) {
    } else if (withCommand && key === 'z') event.shiftKey ? edits.redo() : edits.undo()
    else if (withCommand && key === 'a') setSelectedIds(new Set([...boxes.map((box) => box.id), ...model.linkIdsOf(drawn)]))
    else if (withCommand && key === 'c') copy()
    else if (withCommand && key === 'x') cut()
    else if (withCommand && key === 'v') paste()
    else if (withCommand && key === 'd') duplicate()
    else if ((key === 'Backspace' || key === 'Delete') && selection.size > 0) step(() => model.without(edits.present(), [...selection]))
    else if (isPlain && key in NUDGE_STEPS && selectedBoxes.length > 0) nudge(key as keyof typeof NUDGE_STEPS, event.shiftKey ? SHIFT_NUDGE_STEPS : 1)
    else if (isPlain && key.length === 1 && key !== ' ' && onlySelectedBox !== null) setEditing({ id: onlySelectedBox, startWith: event.key })
    else return
    event.preventDefault()
    event.stopPropagation()
  }

  // Keys are taken on the window before React Flow sees them, so a focused box's own arrow-key move does not run as well as the nudge. They are this canvas's while it was the last thing pressed or focused, since a deleted box leaves the focus on nothing.
  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => shortcuts.current(event)
    const onAttention = (event: Event) => {
      hasKeyboard.current = canvas.current?.contains(event.target as globalThis.Node) ?? false
    }
    window.addEventListener('keydown', onKeyDown, true)
    window.addEventListener('pointerdown', onAttention, true)
    window.addEventListener('focusin', onAttention, true)
    return () => {
      window.removeEventListener('keydown', onKeyDown, true)
      window.removeEventListener('pointerdown', onAttention, true)
      window.removeEventListener('focusin', onAttention, true)
    }
  }, [])

  const actions: CanvasActions = {
    editing,
    onlySelectedBox,
    startEditing: setEditing,
    setText: (id, text) => {
      setEditing(null)
      const edited = attempt(() => model.withText(edits.present(), id, text))
      if (edited === null) return
      edits.step(edited.document)
      // What was pressed to end the edit may be selected by now, and stays so.
      setSelectedIds((selected) => (selected.has(id) ? new Set(edited.selected) : selected))
    },
    startGesture,
    finishGesture,
  }

  return (
    <CanvasActionsContext value={actions}>
      <div className="canvas" ref={canvas}>
        <CanvasMenu {...menu} onInsert={insertPicked} />
        {selection.size > 0 && toolbar?.(selection)}
        {refusal && (
          <p className="canvas-refusal" role="alert">
            {refusal}
          </p>
        )}
        <ReactFlow
          nodes={nodes}
          edges={edges}
          nodeTypes={nodeTypes}
          edgeTypes={edgeTypes}
          connectionMode={ConnectionMode.Loose}
          snapToGrid={settings.snapToGrid}
          snapGrid={[GRID, GRID]}
          minZoom={0.2}
          selectionOnDrag
          panOnDrag={[1, 2]}
          panOnScroll
          zoomOnPinch
          panActivationKeyCode="Space"
          multiSelectionKeyCode="Shift"
          deleteKeyCode={null}
          proOptions={{ hideAttribution: true }}
          onNodesChange={onNodesChange}
          onEdgesChange={(changes) => setSelectedIds((selected) => withSelectChanges(selected, changes.toArray()))}
          onMoveStart={(event) => event && view.onViewMoved()}
          onNodeDragStart={startGesture}
          onNodeDragStop={finishGesture}
          onSelectionDragStart={startGesture}
          onSelectionDragStop={finishGesture}
          onConnect={onConnect}
          onConnectEnd={onConnectEnd}
          onEdgeDoubleClick={linksHaveText ? (_, edge) => setEditing({ id: edge.id }) : undefined}
          onDrop={onDrop}
          onDragOver={onDragOver}
        >
          {settings.grid && <Background gap={GRID} />}
          <Controls showInteractive={false} />
          <AlignmentGuides guides={guides} />
        </ReactFlow>
      </div>
    </CanvasActionsContext>
  )
}

// What every diagram in brood is drawn on: a file's boxes and the lines between them, with adding, selecting, moving, joining, naming, copying and deleting them, and undo. The document stays the one source of truth, changed only through its model. Selection is kept here, since it is not saved.
export function Canvas<Document, Copied>(props: CanvasProps<Document, Copied>) {
  return (
    <ReactFlowProvider>
      <CanvasSurface {...props} />
    </ReactFlowProvider>
  )
}
