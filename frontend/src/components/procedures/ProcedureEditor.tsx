'use client'

import { useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { addTriggerActions } from '@/components/automations/TriggerList'
import { EditableTitle } from '@/components/core/form/EditableTitle'
import { Failure } from '@/components/core/form/Failure'
import { Notice } from '@/components/core/form/Notice'
import { Switch } from '@/components/core/form/Switch'
import { Icon } from '@/components/core/icon/Icon'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import { useAutosave } from '@/hooks/core/useAutosave'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { Procedure, ProcedureNode, ProcedureRun } from '@/types/Procedure'
import type { Refusal } from '@/types/Refusal'
import { cx } from '@/utils/Cx'
import { linkRefusalOf, unusedNodeName, withLink, withNodeRenamed, withoutLink, withoutNode } from '@/utils/ProcedureGraph'
import { ProcedureTerminalAgents } from './ProcedureTerminalAgents'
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
  onStop: (name: string) => Promise<Refusal>
  onDelete: (name: string) => Promise<Refusal>
}

// The server writes a node's fields in an order of its own and leaves out those empty, so nodes are compared field by field.
const comparableNode = (node: ProcedureNode) => ({
  name: node.name,
  after: node.after,
  trigger: node.trigger ? { kind: node.trigger.kind, config: node.trigger.config ?? null } : null,
  automation: node.automation ?? null,
  choose: node.choose ?? false,
})

const comparable = (one: Procedure) => JSON.stringify({ active: one.active, nodes: one.nodes.map(comparableNode), notes: one.notes.trim() })

export function ProcedureEditor({ procedure, saved, latestRun, automations, onSave, onRename, onRun, onStop, onDelete }: ProcedureEditorProps) {
  const [drafted, setDraft] = useState(procedure)
  // The saved procedure the draft began from, so a change to its file made elsewhere can be told from one made here.
  const [base, setBase] = useState(procedure)
  const [changedElsewhere, setChangedElsewhere] = useState(false)
  // The draft last sent to be saved, so one refused is not sent again as it stands, and the file changing to it is not taken for a change made elsewhere.
  const [sent, setSent] = useState<string | null>(null)
  const [selected, setSelected] = useState<string | null>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  // The agents' shells are shown in place of the diagram.
  const [showingTerminalAgents, setShowingTerminalAgents] = useState(false)
  const form = useRefusableSubmit()
  // The name is renamed apart from the draft, at once, so the draft takes whatever it is now.
  const draft = { ...drafted, name: procedure.name }
  const edited = comparable(draft) !== comparable(procedure)
  const save = () => {
    setSent(comparable(draft))
    return onSave(draft)
  }
  const autosave = useAutosave(edited && !form.busy && comparable(draft) !== sent ? comparable(draft) : null, () => void form.run(save))

  // A file changed elsewhere, by hand or by an agent, is taken into a draft with nothing unsaved; a draft with changes of its own keeps them and is warned that its next save writes over the file.
  if (comparable(procedure) !== comparable(base)) {
    setBase(procedure)
    const adopt = comparable(drafted) === comparable(base) || comparable(drafted) === comparable(procedure)
    if (adopt) setDraft(procedure)
    setChangedElsewhere(!adopt && comparable(procedure) !== sent)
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
      <form className="flex min-h-0 flex-1 flex-col gap-3" onSubmit={form.onFormSubmit(save)}>
        <div className="flex flex-wrap items-center gap-4">
          <EditableTitle value={procedure.name} label="Procedure" onRename={onRename} />
          <div className="ml-auto flex items-center gap-3">
            <Switch label="Active" labelHidden checked={draft.active} onChange={changeActive} />
            <button
              type="button"
              aria-label="Terminal Agents"
              title="Terminal Agents"
              aria-pressed={showingTerminalAgents}
              className={cx(ICON_BUTTON, 'ml-0! cursor-pointer text-ink/50 hover:text-ink aria-pressed:bg-ink/9 aria-pressed:text-ink')}
              onClick={() => setShowingTerminalAgents((showing) => !showing)}
            >
              <Icon name="terminal" size={14} />
            </button>
            <button
              type="button"
              aria-label={running ? 'Stop' : 'Run'}
              title={running ? 'Stop' : 'Run'}
              disabled={form.busy}
              className={cx(ICON_BUTTON, 'ml-0! cursor-pointer text-ink/50 hover:text-ink disabled:cursor-default disabled:opacity-50')}
              onClick={() =>
                form.run(async () => (running ? await onStop(draft.name) : ((!saved || edited ? await save() : null) ?? (await onRun(draft.name)))))
              }
            >
              <Icon name={running ? 'stop' : 'play'} size={14} />
            </button>
            <button
              type="button"
              aria-label="Delete Procedure"
              title="Delete Procedure"
              className={cx(ICON_BUTTON, 'ml-0! cursor-pointer text-danger/70 hover:bg-danger/10 hover:text-danger')}
              onClick={() => setConfirmingDelete(true)}
            >
              <Icon name="trash" size={14} />
            </button>
          </div>
        </div>
        {procedure.problem && <Failure message={procedure.problem} />}
        <Notice
          message={
            changedElsewhere ? "This procedure's file changed since you began editing it. Your next change writes your version over it." : null
          }
          onDismiss={() => setChangedElsewhere(false)}
        />
        <Failure message={form.refusal} />

        <div className="flex min-h-[24rem] flex-1">
          {showingTerminalAgents ? (
            <ProcedureTerminalAgents latestRun={latestRun} />
          ) : (
            <ProcedureDiagram
              nodes={draft.nodes}
              addSections={[
                { heading: 'Trigger', actions: addTriggerActions((trigger) => add('trigger', { trigger }, false)) },
                {
                  heading: 'Step',
                  actions: [
                    {
                      id: 'automation',
                      label: 'Automation',
                      icon: 'workflow',
                      // A step names a saved automation, and one naming none is refused.
                      disabled: automations.length === 0,
                      onSelect: () => add('automation', { automation: automations[0] ?? '' }, true),
                    },
                  ],
                },
              ]}
              latestRun={latestRun}
              automations={automations}
              selected={selected}
              onChange={changeNodes}
              onRename={(from, to) => {
                changeNodes((nodes) => withNodeRenamed(nodes, from, to))
                if (selected === from) setSelected(to)
              }}
              onSelect={setSelected}
              onLink={link}
              onUnlink={(from, to) => changeNodes((nodes) => withoutLink(nodes, from, to))}
              onRemove={(name) => {
                changeNodes((nodes) => withoutNode(nodes, name))
                if (selected === name) setSelected(null)
              }}
            />
          )}
        </div>
      </form>

      {confirmingDelete && (
        <DeleteConfirm
          title={`Delete ${procedure.name}?`}
          description={saved ? `Removes procedures/${procedure.name}.md.` : 'This procedure is not saved yet.'}
          confirmLabel="Delete Procedure"
          phraseToType={procedure.name}
          onConfirm={() => {
            autosave.cancel()
            void form.run(() => onDelete(procedure.name))
          }}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </>
  )
}
