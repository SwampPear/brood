import type { Node, NodeProps } from '@xyflow/react'
import { useCanvasActions } from '@/canvas/CanvasActions'
import { CanvasText } from '@/canvas/CanvasText'
import { Handles } from '@/canvas/Handles'
import { Select } from '@/components/form/Select'
import { Icon, type IconName } from '@/components/icon/Icon'
import type { Agent } from '@/types/Agent'
import type { AutomationNode, StepOutcome, Trigger } from '@/types/Automation'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { RepoField } from './RepoField'
import { ScheduleField } from './ScheduleField'

interface CardData extends Record<string, unknown> {
  node: AutomationNode
  outcome: StepOutcome | null
  agents: Agent[]
  onAgent: (agent: string) => void
  onTrigger: (trigger: Trigger) => void
}

export type CardNode = Node<CardData, 'automation'>

const OUTCOME_LOOKS: Record<StepOutcome, string> = {
  pending: 'border-dashed border-fg/30',
  running: 'border-accent ring-2 ring-accent/40 animate-pulse',
  ended: 'border-accent bg-accent/10',
  failed: 'border-danger bg-danger/10',
  'timed out': 'border-danger bg-danger/10',
  interrupted: 'border-dashed border-danger',
  skipped: 'border-dashed border-fg/20 opacity-60',
  'not chosen': 'border-dashed border-fg/20 opacity-60',
}

function iconOf({ trigger, agent }: AutomationNode, agents: Agent[]): IconName {
  if (trigger === null) return agents.some((one) => one.isDecision && one.name === agent) ? 'branch' : AGENT_FILES.icon
  return trigger.kind === 'every' ? 'clock' : trigger.kind === 'github' ? 'plug' : 'play'
}

// What the node is, as the field that changes it.
function NodeField({ node, agents, onAgent, onTrigger }: CardData) {
  const { trigger, agent } = node
  if (trigger?.kind === 'manual') return <span className="text-fg-faint">Run by hand</span>
  if (trigger?.kind === 'every') return <ScheduleField every={trigger.every} onChange={(every) => onTrigger({ kind: 'every', every })} />
  if (trigger?.kind === 'github') return <RepoField on={trigger.on} repo={trigger.repo} onChange={(repo) => onTrigger({ ...trigger, repo })} />
  const names = agents.map((one) => one.name)
  const named = agent === null || names.includes(agent) ? names : [agent, ...names]
  return <Select label="Agent" value={agent ?? ''} options={named.map((name) => ({ value: name, label: name }))} onChange={onAgent} />
}

// A trigger or a step on the canvas. Its name is edited as a shape's text is, and what it is with the field under it.
export function NodeCard({ id, data, selected }: NodeProps<CardNode>) {
  const { node, outcome } = data
  const { editing, startEditing, setText } = useCanvasActions()
  const look = outcome ? OUTCOME_LOOKS[outcome] : 'border-fg/20'
  return (
    <div
      className={`flex size-full flex-col justify-center gap-1.5 rounded-md border bg-surface-raised px-3 text-xs text-fg shadow-sm ${look} ${selected ? 'outline-2 outline-accent' : ''}`}
      role="group"
      aria-label={`${node.name} node${outcome ? `, ${outcome}` : ''}`}
      aria-selected={selected}
    >
      <span className="flex items-center gap-1.5 font-medium" onDoubleClick={() => startEditing({ id })}>
        <Icon name={iconOf(node, data.agents)} size={12} className="shrink-0" />
        {editing?.id === id ? (
          <CanvasText
            label="Node name"
            className="min-w-0 flex-1 resize-none overflow-hidden bg-transparent whitespace-nowrap outline-none"
            oneLine
            text={editing.startWith ?? node.name}
            onDone={(name) => setText(id, name)}
          />
        ) : (
          <span className="min-w-0 flex-1 truncate">{node.name}</span>
        )}
      </span>
      <div className="nodrag flex h-row min-w-0 cursor-default items-center gap-1.5 self-start">
        <NodeField {...data} />
      </div>
      <Handles sides={node.trigger ? ['right'] : ['left', 'right']} />
    </div>
  )
}
