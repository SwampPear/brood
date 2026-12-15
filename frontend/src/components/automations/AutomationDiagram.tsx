'use client'

import '@xyflow/react/dist/style.css'
import { Background, Controls, getViewportForBounds, Handle, type Node, type NodeProps, Position, ReactFlow, useReactFlow } from '@xyflow/react'
import { type CSSProperties, useEffect, useRef } from 'react'
import { Icon, type IconName } from '@/components/icon/Icon'
import { useParentSize } from '@/hooks/core/useParentSize'
import type { AutomationNode, StepOutcome, StepRun } from '@/types/Automation'
import { type Bounds, boundsOf, layoutOf, NODE_HEIGHT, NODE_WIDTH } from '@/utils/automations/AutomationGraph'
import { AGENT_FILES } from '@/utils/agents/Agents'

interface AutomationDiagramProps {
  nodes: AutomationNode[]
  steps: StepRun[] // The latest run's.
}

type DiagramNode = Node<{ node: AutomationNode; outcome: StepOutcome | null }, 'automation'>

const OUTCOME_LOOKS: Record<StepOutcome, string> = {
  pending: 'border-dashed border-fg/30',
  running: 'border-accent ring-2 ring-accent/40 animate-pulse',
  ended: 'border-accent bg-accent/10',
  failed: 'border-danger bg-danger/10',
  'timed out': 'border-danger bg-danger/10',
  interrupted: 'border-dashed border-danger',
  skipped: 'border-dashed border-fg/20 opacity-60',
}

const FLOW_COLORS = {
  '--xy-background-color': 'transparent',
  '--xy-background-pattern-color': 'color-mix(in srgb, var(--color-fg) 15%, transparent)',
  '--xy-edge-stroke': 'color-mix(in srgb, var(--color-fg) 40%, transparent)',
  '--xy-controls-button-background-color': 'var(--color-surface-raised)',
  '--xy-controls-button-background-color-hover': 'var(--color-surface-hover)',
  '--xy-controls-button-color': 'var(--color-fg)',
  '--xy-controls-button-color-hover': 'var(--color-fg)',
  '--xy-controls-button-border-color': 'var(--color-border)',
} as CSSProperties

const GITHUB_WORDS: Record<string, string> = { pull_request: 'New pull request in', issue: 'New issue in' }

function iconOf({ trigger }: AutomationNode): IconName {
  if (trigger === null) return AGENT_FILES.icon
  return trigger.kind === 'every' ? 'clock' : trigger.kind === 'github' ? 'plug' : 'play'
}

function wordsOf({ trigger, agent }: AutomationNode): string {
  if (trigger === null) return agent ?? 'Neither a trigger nor an agent'
  if (trigger.kind === 'every') return `Every ${trigger.every}`
  return trigger.kind === 'manual' ? 'Run by hand' : `${GITHUB_WORDS[trigger.on] ?? trigger.on} ${trigger.repo}`
}

function NodeCard({ data: { node, outcome } }: NodeProps<DiagramNode>) {
  const words = wordsOf(node)
  return (
    <div
      className={`flex flex-col justify-center gap-1 rounded-md border bg-surface-raised px-3 py-2 text-xs text-fg ${outcome ? OUTCOME_LOOKS[outcome] : 'border-fg/20'}`}
      style={{ width: NODE_WIDTH, height: NODE_HEIGHT }}
      role="group"
      aria-label={`${node.name} node${outcome ? `, ${outcome}` : ''}`}
    >
      {!node.trigger && <Handle type="target" position={Position.Left} />}
      <span className="flex items-center gap-1.5 font-medium">
        <Icon name={iconOf(node)} size={12} className="shrink-0" />
        <span className="truncate">{node.name}</span>
      </span>
      <span className="truncate text-fg-faint" title={words}>
        {words}
      </span>
      <Handle type="source" position={Position.Right} />
    </div>
  )
}

const NODE_TYPES = { automation: NodeCard }

// Fits the whole graph in view from its layout, again whenever the graph or the room for it changes, as when its tab is first shown.
function FitOnChange({ bounds, room }: { bounds: Bounds; room: { width: number; height: number } | null }) {
  const flow = useReactFlow()
  const key = JSON.stringify([bounds, room])
  useEffect(() => {
    if (room && room.width > 0) void flow.setViewport(getViewportForBounds(bounds, room.width, room.height, 0.2, 1.2, 32))
  }, [key])
  return null
}

// An automation as a diagram laid out from its links, each node coloured by how the latest run went with it.
export function AutomationDiagram({ nodes, steps }: AutomationDiagramProps) {
  const inside = useRef<HTMLDivElement>(null)
  const room = useParentSize(inside)
  const placed = layoutOf(nodes)
  const names = new Set(nodes.map((node) => node.name))
  const diagramNodes: DiagramNode[] = nodes.map((node) => ({
    id: node.name,
    type: 'automation',
    position: placed[node.name],
    // Given rather than measured, since the nodes are made afresh each render and one not yet measured is hidden.
    width: NODE_WIDTH,
    height: NODE_HEIGHT,
    data: { node, outcome: steps.find((step) => step.node === node.name)?.outcome ?? null },
  }))
  const edges = nodes.flatMap((node) =>
    node.after.filter((from) => names.has(from)).map((from) => ({ id: JSON.stringify([from, node.name]), source: from, target: node.name })),
  )
  return (
    <div className="relative h-80 overflow-hidden rounded-md border border-border" role="figure" aria-label="Diagram">
      <ReactFlow
        nodes={diagramNodes}
        edges={edges}
        nodeTypes={NODE_TYPES}
        nodesDraggable={false}
        nodesConnectable={false}
        nodesFocusable={false}
        edgesFocusable={false}
        elementsSelectable={false}
        zoomOnScroll={false}
        preventScrolling={false}
        proOptions={{ hideAttribution: true }}
        style={FLOW_COLORS}
      >
        <Background />
        <Controls showInteractive={false} showFitView={false} />
        <FitOnChange bounds={boundsOf(Object.values(placed))} room={room} />
      </ReactFlow>
      <div ref={inside} className="hidden" />
    </div>
  )
}
