'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { Button } from '@/components/core/form/Button'
import { EditableTitle } from '@/components/core/form/EditableTitle'
import { Failure } from '@/components/core/form/Failure'
import { Notice } from '@/components/core/form/Notice'
import { Switch } from '@/components/core/form/Switch'
import { Icon } from '@/components/core/icon/Icon'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { Procedure, ProcedureNode, ProcedureRun } from '@/types/Procedure'
import type { Refusal } from '@/types/Refusal'
import { linkRefusalOf, unusedNodeName, withLink, withoutLink, withoutNode } from '@/utils/ProcedureGraph'
import { NodePanel } from './NodePanel'
import { ProcedureDiagram } from './ProcedureDiagram'

interface ProcedureEditorProps {
  procedure: Procedure
  // A draft has no file yet: deleting it only drops it from the page.
  saved: boolean
  latestRun: ProcedureRun | null
  // The project's saved automations, which an automation step can name.
  automations: string[]
  onSave: (procedure: Procedure) => Promise<Refusal>
  onRename: (name: string) => Promise<Refusal>
  onRun: (name: string) => Promise<Refusal>
  onDelete: (name: string) => Promise<Refusal>
}

// The server writes a node's fields in an order of its own and leaves out those empty, so nodes are compared field by field.
const comparableNode = (node: ProcedureNode) => ({
  name: node.name,
  after: node.after,
  trigger: node.trigger ? { kind: node.trigger.kind, config: node.trigger.config ?? null } : null,
  automation: node.automation ?? null,
})

const comparable = (one: Procedure) => JSON.stringify({ active: one.active, nodes: one.nodes.map(comparableNode), notes: one.notes.trim() })

export function ProcedureEditor({ procedure, saved, latestRun, automations, onSave, onRename, onRun, onDelete }: ProcedureEditorProps) {
  const [drafted, setDraft] = useState(procedure)
  // The saved procedure the draft began from, so a change to its file made elsewhere can be told from one made here.
  const [base, setBase] = useState(procedure)
  const [changedElsewhere, setChangedElsewhere] = useState(false)
  const [selected, setSelected] = useState<string | null>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const form = useRefusableSubmit()
  // The name is renamed apart from the draft, at once, so the draft takes whatever it is now.
  const draft = { ...drafted, name: procedure.name }
  const changed = !saved || comparable(draft) !== comparable(procedure)

  // A file changed elsewhere, by hand or by an agent, is taken into a draft with nothing unsaved; a draft with changes of its own keeps them and is warned that saving writes over the file.
  if (comparable(procedure) !== comparable(base)) {
    setBase(procedure)
    const adopt = comparable(drafted) === comparable(base) || comparable(drafted) === comparable(procedure)
    if (adopt) setDraft(procedure)
    setChangedElsewhere(!adopt)
  }

  const changeNodes = form.changing((change: (nodes: ProcedureNode[]) => ProcedureNode[]) =>
    setDraft((current) => ({ ...current, nodes: change(current.nodes) })),
  )
  const changeActive = form.changing((active: boolean) => setDraft((current) => ({ ...current, active })))
  const selectedNode = draft.nodes.find((node) => node.name === selected) ?? null
  const running = latestRun?.outcome === 'running'

  // A new step comes after the node chosen, so a chain is built by adding one step after another.
  const add = (base: string, fields: Omit<ProcedureNode, 'name' | 'after'>, afterSelected: boolean) => {
    const name = unusedNodeName(draft.nodes, base)
    const after = afterSelected && selectedNode ? [selectedNode.name] : []
    changeNodes((nodes) => [...nodes, { name, after, ...fields }])
    setSelected(name)
  }

  const link = (from: string, to: string) => {
    const refusal = linkRefusalOf(draft.nodes, from, to)
    if (refusal) return form.refuse(refusal)
    changeNodes((nodes) => withLink(nodes, from, to))
  }

  return (
    <>
      <form className="flex min-h-0 flex-1 flex-col gap-3" onSubmit={form.onFormSubmit(() => onSave(draft))}>
        <div className="flex flex-wrap items-start gap-4">
          <div className="flex flex-col gap-2">
            <EditableTitle value={procedure.name} label="Procedure" onRename={onRename} />
            <Switch label="Active" checked={draft.active} onChange={changeActive} />
          </div>
          <div className="ml-auto flex gap-2">
            <Button submit disabled={!changed || form.busy}>
              Save
            </Button>
            <Button
              disabled={running || form.busy}
              onClick={() => form.run(async () => (changed ? await onSave(draft) : null) ?? (await onRun(draft.name)))}
            >
              Run Now
            </Button>
            <Button danger onClick={() => setConfirmingDelete(true)}>
              Delete…
            </Button>
          </div>
        </div>
        {procedure.problem && <Failure message={procedure.problem} />}
        <Notice
          message={changedElsewhere ? "This procedure's file changed since you began editing it. Saving writes your version over it." : null}
          onDismiss={() => setChangedElsewhere(false)}
        />
        <Failure message={form.refusal} />

        <div className="flex gap-2">
          <Button onClick={() => add('trigger', { trigger: { kind: 'manual', config: null } }, false)}>
            <span className="inline-flex items-center gap-1">
              <Icon name="plus" size={12} />
              Add Trigger
            </span>
          </Button>
          <Button onClick={() => add('automation', { automation: automations[0] ?? '' }, true)}>
            <span className="inline-flex items-center gap-1">
              <Icon name="plus" size={12} />
              Add Automation
            </span>
          </Button>
        </div>

        <div className="flex min-h-[24rem] flex-1 gap-3">
          <ProcedureDiagram
            nodes={draft.nodes}
            latestRun={latestRun}
            selected={selected}
            onSelect={setSelected}
            onLink={link}
            onUnlink={(from, to) => changeNodes((nodes) => withoutLink(nodes, from, to))}
            onRemove={(name) => {
              changeNodes((nodes) => withoutNode(nodes, name))
              if (selected === name) setSelected(null)
            }}
          />
          {selectedNode && (
            <NodePanel
              node={selectedNode}
              nodes={draft.nodes}
              step={latestRun?.steps.find((step) => step.node === selectedNode.name) ?? null}
              automations={automations}
              onChange={(change) => changeNodes(change)}
              onRenamed={setSelected}
              onRemove={() => {
                changeNodes((nodes) => withoutNode(nodes, selectedNode.name))
                setSelected(null)
              }}
            />
          )}
        </div>
      </form>

      {confirmingDelete && (
        <Confirm
          title={`Delete ${procedure.name}?`}
          confirmLabel="Delete Procedure"
          onConfirm={() => void form.run(() => onDelete(procedure.name))}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </>
  )
}
