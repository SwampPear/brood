import type { Node, NodeProps } from '@xyflow/react'
import { useCanvasActions } from '@/canvas/CanvasActions'
import { CanvasText } from '@/canvas/CanvasText'
import { Handles } from '@/canvas/Handles'
import { Menu } from '@/components/core/Menu'
import { SELECT_ANCHOR } from '@/components/form/Select'
import { Icon, type IconName } from '@/components/icon/Icon'
import type { Agent } from '@/types/Agent'
import type { AutomationNode, StepOutcome, Trigger } from '@/types/Automation'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { namedMenuOf } from '@/utils/core/Menus'
import { RepoField } from './RepoField'
import { ScheduleField } from './ScheduleField'

interface CardData extends Record<string, unknown> {
  node: AutomationNode
  outcome: StepOutcome | null
  agents: Agent[]
  automations: string[] // Those it can run as a step.
  onAgent: (agent: string) => void
  onAutomation: (automation: string) => void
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

function iconOf({ trigger, agent, automation, output }: AutomationNode, agents: Agent[]): IconName {
  if (output) return 'check'
  if (automation !== null) return AUTOMATION_FILES.icon
  if (trigger === null) return agents.some((one) => one.isDecision && one.name === agent) ? 'branch' : AGENT_FILES.icon
  if (trigger.kind === 'input') return 'chevron-right'
  if (trigger.kind === 'github') return trigger.on === 'issue' ? 'issue' : trigger.on === 'pull_request' ? 'pull-request' : 'github'
  return trigger.kind === 'every' ? 'clock' : 'play'
}

// One of some names, picked through the folders they are kept in. One no longer among them is still shown.
function NamedField({ label, names, chosen, onChoose }: { label: string; names: string[]; chosen: string | null; onChoose: (name: string) => void }) {
  const named = chosen === null || names.includes(chosen) ? names : [chosen, ...names]
  return (
    <Menu label={label} sections={namedMenuOf(named, chosen, onChoose)} anchorClass={SELECT_ANCHOR}>
      <span className="truncate">{chosen ?? label}</span>
      <Icon name="chevrons-up-down" size={12} className="shrink-0 opacity-75" />
    </Menu>
  )
}

// What the node is, as the field that changes it.
function NodeField({ node, agents, automations, onAgent, onAutomation, onTrigger }: CardData) {
  const { trigger, agent, automation, output } = node
  if (output) return <span className="text-fg-faint">Handed back to the automation that runs it</span>
  if (trigger?.kind === 'manual') return <span className="text-fg-faint">Run by hand</span>
  if (trigger?.kind === 'input') return <span className="text-fg-faint">Handed in by the automation that runs it</span>
  if (trigger?.kind === 'every') return <ScheduleField every={trigger.every} onChange={(every) => onTrigger({ kind: 'every', every })} />
  if (trigger?.kind === 'github') return <RepoField on={trigger.on} repo={trigger.repo} onChange={(repo) => onTrigger({ ...trigger, repo })} />
  if (automation !== null) return <NamedField label="Automation" names={automations} chosen={automation} onChoose={onAutomation} />
  return <NamedField label="Agent" names={agents.map((one) => one.name)} chosen={agent} onChoose={onAgent} />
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
      <Handles sides={node.trigger ? ['right'] : node.output ? ['left'] : ['left', 'right']} />
    </div>
  )
}
