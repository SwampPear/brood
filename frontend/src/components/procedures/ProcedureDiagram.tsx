'use client'

import '@xyflow/react/dist/style.css'
import {
  Background,
  Controls,
  Handle,
  Position,
  ReactFlow,
  getViewportForBounds,
  useReactFlow,
  type Edge,
  type Node,
  type NodeProps,
} from '@xyflow/react'
import { useEffect, useRef, useState } from 'react'
import { useParentSize } from '@/hooks/core/useParentSize'
import { TRIGGER_KIND_LABELS } from '@/components/automations/TriggerList'
import { Icon, type IconName } from '@/components/core/icon/Icon'
import { Menu, type MenuSection } from '@/components/core/menu/Menu'
import { Select } from '@/components/core/menu/Select'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import { ScheduleField } from '@/components/automations/ScheduleField'
import { nodeKindOf, type ProcedureNode, type ProcedureRun, type StepOutcome } from '@/types/Procedure'
import { cx } from '@/utils/Cx'
import { layoutOf, NODE_HEIGHT, NODE_WIDTH, type Point } from '@/utils/ProcedureGraph'

interface ProcedureDiagramProps {
  nodes: ProcedureNode[]
  // What the button floating over the diagram offers to add.
  addSections: MenuSection[]
  latestRun: ProcedureRun | null
  // The project's saved automations, which an automation step can name.
  automations: string[]
  selected: string | null
  onChange: (change: (nodes: ProcedureNode[]) => ProcedureNode[]) => void
  onRename: (from: string, to: string) => void
  onSelect: (name: string | null) => void
  onLink: (from: string, to: string) => void
  onUnlink: (from: string, to: string) => void
  onRemove: (name: string) => void
}

interface NodeData extends Record<string, unknown> {
  node: ProcedureNode
  outcome: StepOutcome | null
  nodes: ProcedureNode[]
  automations: string[]
  onChange: (change: (nodes: ProcedureNode[]) => ProcedureNode[]) => void
  onRename: (from: string, to: string) => void
  onRemove: (name: string) => void
}

type DiagramNode = Node<NodeData, 'procedure'>

const OUTCOME_LOOKS: Record<StepOutcome, string> = {
  pending: 'border-dashed border-ink/30',
  running: 'border-accent ring-2 ring-accent/40 animate-pulse',
  ended: 'border-opal-mint bg-opal-mint/15',
  failed: 'border-danger bg-danger/10',
  'timed out': 'border-danger bg-danger/10',
  interrupted: 'border-opal-gold bg-opal-gold/15',
  skipped: 'border-dashed border-ink/20 opacity-60',
  'not chosen': 'border-dashed border-ink/20 opacity-60',
}

function iconOf(node: ProcedureNode): IconName {
  if (node.trigger) return node.trigger.kind === 'manual' ? 'bolt' : 'clock'
  return 'workflow'
}

function nameRefusalOf(nodes: ProcedureNode[], current: string, name: string): string | null {
  if (name.trim() === '' || name.includes(',')) return 'Name it with no comma.'
  if (name !== current && nodes.some((node) => node.name === name)) return `${name} is taken.`
  return null
}

// A node is edited on its own card: its name, a trigger's schedule or a step's automation, and its removal. Its fields carry nodrag so a press on one is not taken for the diagram's.
function ProcedureNodeCard({ data, selected }: NodeProps<DiagramNode>) {
  const { node, outcome, nodes, automations, onChange, onRename, onRemove } = data
  // The name is typed apart and taken once it is left or entered, since links are by name and the card is made afresh under a new one.
  const [typedName, setTypedName] = useState(node.name)
  const nameRefusal = nameRefusalOf(nodes, node.name, typedName)
  const change = (fields: Partial<ProcedureNode>) =>
    onChange((current) => current.map((one) => (one.name === node.name ? { ...one, ...fields } : one)))
  const takeName = () => {
    if (nameRefusal !== null) return setTypedName(node.name)
    if (typedName !== node.name) onRename(node.name, typedName)
  }

  return (
    <div
      className={cx(
        'flex flex-col justify-center gap-1 rounded-md border bg-raised px-3 py-2 text-xs text-ink shadow-sm',
        outcome ? OUTCOME_LOOKS[outcome] : 'border-ink/20',
        selected && 'outline-2 outline-offset-2 outline-accent',
      )}
      style={{ width: NODE_WIDTH, height: NODE_HEIGHT }}
      aria-label={`${node.name} node${outcome ? `, ${outcome}` : ''}`}
      data-outcome={outcome ?? undefined}
    >
      {!node.trigger && <Handle type="target" position={Position.Left} aria-label={`Link to ${node.name}`} />}
      <span className="flex items-center gap-1.5 font-medium">
        <Icon name={iconOf(node)} size={12} className="shrink-0" />
        <input
          className="nodrag -mx-1 min-w-0 flex-1 rounded-sm bg-transparent px-1 font-medium text-ink outline-none hover:bg-ink/6 focus:bg-ink/9 aria-invalid:ring-1 aria-invalid:ring-danger"
          aria-label="Node name"
          aria-invalid={nameRefusal !== null ? true : undefined}
          title={nameRefusal ?? undefined}
          value={typedName}
          onChange={(event) => setTypedName(event.target.value)}
          onBlur={takeName}
          onKeyDown={(event) => event.key === 'Enter' && event.currentTarget.blur()}
        />
        {nodeKindOf(node) === 'automation' && (
          <button
            type="button"
            aria-label="Choose What Continues"
            title={node.choose ? 'Its terminal agent chooses which steps after it continue' : 'Every step after it continues'}
            aria-pressed={node.choose ?? false}
            className={cx(ICON_BUTTON, 'nodrag cursor-pointer aria-pressed:bg-ink/9 aria-pressed:text-ink')}
            onClick={() => change({ choose: !node.choose })}
          >
            <Icon name="branch" size={12} />
          </button>
        )}
        <button
          type="button"
          aria-label="Remove Node"
          title="Remove"
          className={cx(ICON_BUTTON, 'nodrag cursor-pointer')}
          onClick={() => onRemove(node.name)}
        >
          <Icon name="trash" size={12} />
        </button>
      </span>
      <span className="nodrag flex min-h-row items-center gap-2 text-ink-faint">
        {node.trigger?.kind === 'every' && (
          <ScheduleField label="Schedule" every={node.trigger.config} onChange={(config) => change({ trigger: { kind: 'every', config } })} />
        )}
        {node.trigger?.kind === 'manual' && TRIGGER_KIND_LABELS.manual}
        {nodeKindOf(node) === 'automation' &&
          (automations.length === 0 ? (
            'No automations to run yet'
          ) : (
            <Select
              compact
              label="Automation"
              value={node.automation ?? ''}
              options={automations.map((name) => ({ value: name, label: name }))}
              onChange={(automation) => change({ automation })}
            />
          ))}
        {nodeKindOf(node) === null && 'Not one thing'}
      </span>
      <Handle type="source" position={Position.Right} aria-label={`Link from ${node.name}`} />
    </div>
  )
}

const NODE_TYPES = { procedure: ProcedureNodeCard }

const edgeIdOf = (from: string, to: string) => JSON.stringify([from, to])

// A link out of a choosing step is dashed, since its step may not continue.
const CHOSEN_LINK = { strokeDasharray: '6 4' }

const ADD_NODE =
  'grid size-7 cursor-pointer place-items-center rounded-sm border border-ink/15 bg-raised text-ink/60 shadow-sm transition-colors hover:border-ink/25 hover:text-ink focus-visible:outline-none data-[state=open]:border-ink/25 data-[state=open]:text-ink'

interface Bounds {
  x: number
  y: number
  width: number
  height: number
}

function boundsOf(placed: Point[]): Bounds {
  if (placed.length === 0) return { x: 0, y: 0, width: NODE_WIDTH, height: NODE_HEIGHT }
  const xs = placed.map((point) => point.x)
  const ys = placed.map((point) => point.y)
  const x = Math.min(...xs)
  const y = Math.min(...ys)
  return { x, y, width: Math.max(...xs) + NODE_WIDTH - x, height: Math.max(...ys) + NODE_HEIGHT - y }
}

// Fits the whole graph in view, from the layout rather than from measured nodes, again whenever the graph or the room for it changes.
function FitOnChange({ bounds, room }: { bounds: Bounds; room: { width: number; height: number } | null }) {
  const flow = useReactFlow()
  const key = JSON.stringify([bounds, room])
  useEffect(() => {
    if (room) void flow.setViewport(getViewportForBounds(bounds, room.width, room.height, 0.2, 1.2, 32))
  }, [key])
  return null
}

// The procedure as a diagram laid out from its links: drag from a node's right edge to another's left to make one come after it, edit a node on its card, and select a link or node and press Delete to remove it.
export function ProcedureDiagram({
  nodes,
  addSections,
  latestRun,
  automations,
  selected,
  onSelect,
  onChange,
  onRename,
  onLink,
  onUnlink,
  onRemove,
}: ProcedureDiagramProps) {
  const [selectedEdge, setSelectedEdge] = useState<string | null>(null)
  const inside = useRef<HTMLDivElement>(null)
  const room = useParentSize(inside)
  const placed = layoutOf(nodes)
  const diagramNodes: DiagramNode[] = nodes.map((node) => ({
    id: node.name,
    type: 'procedure',
    position: placed[node.name] ?? { x: 0, y: 0 },
    // Every card is the same size, given here so a node is never left hidden waiting to be measured: the nodes are made afresh each render, which drops what the diagram measured.
    width: NODE_WIDTH,
    height: NODE_HEIGHT,
    selected: node.name === selected,
    data: {
      node,
      outcome: latestRun?.steps.find((step) => step.node === node.name)?.outcome ?? null,
      nodes,
      automations,
      onChange,
      onRename,
      onRemove,
    },
  }))
  const edges: Edge[] = nodes.flatMap((node) =>
    node.after.map((from) => ({
      id: edgeIdOf(from, node.name),
      source: from,
      target: node.name,
      selected: edgeIdOf(from, node.name) === selectedEdge,
      style: nodes.some((one) => one.name === from && one.choose) ? CHOSEN_LINK : undefined,
    })),
  )

  return (
    <div className="relative min-w-0 flex-1 overflow-hidden rounded-md border border-ink/15 bg-ground" aria-label="Diagram" role="figure">
      <ReactFlow
        nodes={diagramNodes}
        edges={edges}
        nodeTypes={NODE_TYPES}
        nodesDraggable={false}
        proOptions={{ hideAttribution: true }}
        deleteKeyCode={['Backspace', 'Delete']}
        onNodeClick={(_, node) => {
          setSelectedEdge(null)
          onSelect(node.id)
        }}
        onEdgeClick={(_, edge) => {
          onSelect(null)
          setSelectedEdge(edge.id)
        }}
        onPaneClick={() => {
          setSelectedEdge(null)
          onSelect(null)
        }}
        onConnect={(connection) => connection.source && connection.target && onLink(connection.source, connection.target)}
        onEdgesDelete={(removed) => removed.forEach((edge) => onUnlink(edge.source, edge.target))}
        onNodesDelete={(removed) => removed.forEach((node) => onRemove(node.id))}
      >
        <Background />
        <Controls showInteractive={false} />
        <FitOnChange bounds={boundsOf(Object.values(placed))} room={room} />
      </ReactFlow>
      <div className="absolute top-2 left-2 z-10">
        <Menu label="Add Node" anchorLabel="Add Node" anchorClass={ADD_NODE} sections={addSections}>
          <Icon name="plus" size={14} />
        </Menu>
      </div>
      <div ref={inside} className="hidden" />
    </div>
  )
}
