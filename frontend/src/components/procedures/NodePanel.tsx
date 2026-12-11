'use client'

import { useState } from 'react'
import { Button } from '@/components/core/form/Button'
import { TriggerField } from '@/components/automations/TriggerField'
import { NameField } from '@/components/core/form/NameField'
import { Select } from '@/components/core/menu/Select'
import { Caption, Hint } from '@/components/settings/Layout'
import { nodeKindOf, type ProcedureNode, type StepRun } from '@/types/Procedure'
import { linkRefusalOf, withLink, withNodeRenamed, withoutLink } from '@/utils/ProcedureGraph'

interface NodePanelProps {
  node: ProcedureNode
  nodes: ProcedureNode[]
  // How the node did in the procedure's latest run, if it was in it.
  step: StepRun | null
  automations: string[]
  onChange: (change: (nodes: ProcedureNode[]) => ProcedureNode[]) => void
  onRenamed: (name: string) => void
  onRemove: () => void
}

function nameRefusalOf(nodes: ProcedureNode[], current: string, name: string): string | null {
  if (name.trim() === '' || name.includes(',')) return 'Name it with no comma.'
  if (name !== current && nodes.some((node) => node.name === name)) return `${name} is taken.`
  return null
}

export function NodePanel({ node, nodes, step, automations, onChange, onRenamed, onRemove }: NodePanelProps) {
  // The name is typed apart and taken only once it is sound, since links are by name.
  const [typedName, setTypedName] = useState(node.name)
  // Another node chosen, or this one renamed elsewhere, shows its own name.
  const [shownNode, setShownNode] = useState(node.name)
  if (node.name !== shownNode) {
    setShownNode(node.name)
    if (node.name !== typedName) setTypedName(node.name)
  }
  const nameRefusal = nameRefusalOf(nodes, node.name, typedName)
  const kind = nodeKindOf(node)
  const change = (fields: Partial<ProcedureNode>) =>
    onChange((current) => current.map((one) => (one.name === node.name ? { ...one, ...fields } : one)))
  const others = nodes.filter((other) => other.name !== node.name)

  const rename = (name: string) => {
    setTypedName(name)
    if (nameRefusalOf(nodes, node.name, name) !== null || name === node.name) return
    onChange((current) => withNodeRenamed(current, node.name, name))
    onRenamed(name)
  }

  return (
    <aside className="flex w-80 shrink-0 flex-col gap-4 overflow-auto rounded-md border border-ink/15 bg-raised p-4" aria-label="Node">
      <Caption name="Name">
        <NameField label="Node name" labelHidden value={typedName} onChange={rename} refusal={nameRefusal} placeholder="triage" autoFocus={false} />
      </Caption>

      {kind === 'trigger' && node.trigger && (
        <Caption name="Trigger">
          <TriggerField trigger={node.trigger} kindLabel="Trigger kind" everyLabel="Schedule" onChange={(trigger) => change({ trigger })} />
        </Caption>
      )}

      {kind === 'automation' && (
        <Caption name="Automation">
          {automations.length === 0 ? (
            <Hint>This project has no automations to run yet.</Hint>
          ) : (
            <Select
              label="Automation"
              value={node.automation ?? ''}
              options={automations.map((name) => ({ value: name, label: name }))}
              onChange={(automation) => change({ automation })}
            />
          )}
        </Caption>
      )}

      {kind !== 'trigger' && others.length > 0 && (
        <Caption name="Comes after">
          <ul className="m-0 flex list-none flex-col gap-1 p-0 font-normal" aria-label="Comes after">
            {others.map((other) => {
              const linked = node.after.includes(other.name)
              const refusal = linked ? null : linkRefusalOf(nodes, other.name, node.name)
              return (
                <li key={other.name}>
                  <label className="flex items-center gap-2" title={refusal ?? undefined}>
                    <input
                      type="checkbox"
                      checked={linked}
                      disabled={refusal !== null}
                      onChange={() =>
                        onChange((current) => (linked ? withoutLink(current, other.name, node.name) : withLink(current, other.name, node.name)))
                      }
                    />
                    {other.name}
                  </label>
                </li>
              )
            })}
          </ul>
        </Caption>
      )}

      {step && (
        <Caption name="Latest run">
          <p className="m-0 font-normal" aria-label="Step outcome">
            {step.outcome}
            {step.error ? `: ${step.error}` : ''}
          </p>
        </Caption>
      )}

      <div>
        <Button danger onClick={onRemove}>
          Remove Node
        </Button>
      </div>
    </aside>
  )
}
