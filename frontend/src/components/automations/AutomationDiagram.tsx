'use client'

import { Canvas } from '@/canvas/Canvas'
import type { CanvasGroup, CanvasKind } from '@/canvas/CanvasMenu'
import { useCanvasHistory } from '@/canvas/useCanvasHistory'
import { Icon, type IconName } from '@/components/icon/Icon'
import type { Agent } from '@/types/Agent'
import type { StepRun } from '@/types/Automation'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { withAgent, withAutomation, withTrigger } from '@/utils/automations/AutomationFile'
import { NODE_HEIGHT, NODE_WIDTH } from '@/utils/automations/AutomationGraph'
import { automationModel, linksOf, placedNodesOf } from '@/utils/automations/AutomationModel'
import { LinkEdge } from './LinkEdge'
import { type CardNode, NodeCard } from './NodeCard'

interface AutomationDiagramProps {
  text: string // The automation's file, whose nodes read.
  onChange: (text: string) => void
  steps: StepRun[] // The latest run's.
  agents: Agent[]
  automations: string[] // Those it can run as steps.
}

const NODE_TYPES = { automation: NodeCard }
const EDGE_TYPES = { link: LinkEdge }

const kindOf = (kind: string, name: string, icon: IconName): CanvasKind => ({ kind, name, preview: <Icon name={icon} size={12} /> })

const TRIGGERS: CanvasGroup = {
  name: 'Trigger',
  preview: <Icon name="play" size={12} />,
  entries: [
    kindOf('manual', 'Manual', 'play'),
    kindOf('input', 'Input', 'chevron-right'),
    kindOf('every', 'Schedule', 'clock'),
    {
      name: 'GitHub',
      preview: <Icon name="github" size={12} />,
      entries: [kindOf('pull_request', 'Pull Request', 'pull-request'), kindOf('issue', 'Issue', 'issue')],
    },
  ],
}

const asIs = (text: string) => text

// An automation on brood's canvas: each node a card that is edited in place and coloured by how the latest run went with it. A step runs an agent or an automation there is, so with none of either there is no such step to add.
export function AutomationDiagram({ text, onChange, steps, agents, automations }: AutomationDiagramProps) {
  const { document, edits } = useCanvasHistory({ text, parse: asIs, serialize: asIs, empty: '', onChange })

  function flowOf(text: string, selected: Set<string>) {
    const placed = placedNodesOf(text)
    return {
      nodes: placed.map(({ node, at }): CardNode => ({
        id: node.name,
        type: 'automation',
        position: at,
        // Given with its size, since React Flow hides a node it has not measured, and they are made afresh on each change.
        width: NODE_WIDTH,
        height: NODE_HEIGHT,
        measured: { width: NODE_WIDTH, height: NODE_HEIGHT },
        selected: selected.has(node.name),
        data: {
          node,
          outcome: steps.find((step) => step.node === node.name)?.outcome ?? null,
          agents,
          automations,
          onAgent: (agent) => edits.step(withAgent(edits.present(), node.name, agent)),
          onAutomation: (automation) => edits.step(withAutomation(edits.present(), node.name, automation)),
          onTrigger: (trigger) => edits.step(withTrigger(edits.present(), node.name, trigger)),
        },
      })),
      edges: linksOf(placed.map(({ node }) => node)).map(({ id, from, to }) => ({
        id,
        type: 'link',
        source: from,
        target: to,
        sourceHandle: 'right',
        targetHandle: 'left',
        selected: selected.has(id),
        ariaLabel: `Line from ${from} to ${to}`,
      })),
    }
  }

  return (
    <div className="min-h-0 flex-1 overflow-hidden rounded-md border border-border" role="figure" aria-label="Diagram">
      <Canvas
        document={document}
        edits={edits}
        model={automationModel(agents, automations)}
        flowOf={flowOf}
        nodeTypes={NODE_TYPES}
        edgeTypes={EDGE_TYPES}
        menu={{
          label: 'Add Node',
          listLabel: 'Nodes',
          kinds: [
            ...(agents.length > 0 ? [kindOf('agent', 'Agent', AGENT_FILES.icon)] : []),
            ...(automations.length > 0 ? [kindOf('automation', 'Automation', AUTOMATION_FILES.icon)] : []),
            TRIGGERS,
            kindOf('output', 'Output', 'check'),
          ],
        }}
        mostFittedZoom={1}
      />
    </div>
  )
}
