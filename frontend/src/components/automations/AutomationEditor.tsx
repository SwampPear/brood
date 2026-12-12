'use client'

import { useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { addTriggerActions } from './TriggerActions'
import { EditableTitle } from '@/components/core/form/EditableTitle'
import { Failure } from '@/components/core/form/Failure'
import { Notice } from '@/components/core/form/Notice'
import { Switch } from '@/components/core/form/Switch'
import { IconButton } from '@/components/core/surface/IconButton'
import { useFileDraft } from '@/hooks/core/useFileDraft'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { Automation, AutomationNode, AutomationRun } from '@/types/Automation'
import type { Refusal } from '@/types/Refusal'
import { linkRefusalOf, unusedNodeName, withLink, withNodeRenamed, withoutLink, withoutNode } from '@/utils/automations/AutomationGraph'
import { AutomationTerminalAgents } from './AutomationTerminalAgents'
import { AutomationDiagram } from './AutomationDiagram'

interface AutomationEditorProps {
  automation: Automation
  // A draft has no file yet: deleting it only drops it from the page.
  saved: boolean
  latestRun: AutomationRun | null
  // The project's saved agents, which an agent step can name.
  agents: string[]
  onSave: (automation: Automation) => Promise<Refusal>
  onRename: (name: string) => Promise<Refusal>
  onRun: (name: string) => Promise<Refusal>
  onStop: (name: string) => Promise<Refusal>
  onDelete: (name: string) => Promise<Refusal>
}

// The server writes a node's fields in an order of its own and leaves out those empty, so nodes are compared field by field.
const comparableNode = (node: AutomationNode) => ({
  name: node.name,
  after: node.after,
  trigger: node.trigger ? { kind: node.trigger.kind, config: node.trigger.config ?? null } : null,
  agent: node.agent ?? null,
  choose: node.choose ?? false,
})

const comparable = (one: Automation) => JSON.stringify({ active: one.active, nodes: one.nodes.map(comparableNode), notes: one.notes.trim() })

export function AutomationEditor({ automation, saved, latestRun, agents, onSave, onRename, onRun, onStop, onDelete }: AutomationEditorProps) {
  const [selected, setSelected] = useState<string | null>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  // The agents' shells are shown in place of the diagram.
  const [showingTerminalAgents, setShowingTerminalAgents] = useState(false)
  const form = useRefusableSubmit()
  const { draft, setDraft, edited, save, cancelAutosave, changedElsewhere, dismissChangedElsewhere } = useFileDraft({
    file: automation,
    comparable,
    onSave,
    busy: form.busy,
    run: form.run,
  })

  const changeNodes = form.changing((change: (nodes: AutomationNode[]) => AutomationNode[]) =>
    setDraft((current) => ({ ...current, nodes: change(current.nodes) })),
  )
  const changeActive = form.changing((active: boolean) => setDraft((current) => ({ ...current, active })))
  const selectedNode = draft.nodes.find((node) => node.name === selected) ?? null
  const running = latestRun?.outcome === 'running'

  // A new step comes after the node chosen, so a chain is built by adding one step after another.
  const add = (base: string, fields: Omit<AutomationNode, 'name' | 'after'>, afterSelected: boolean) => {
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
          <EditableTitle value={automation.name} label="Automation" onRename={onRename} />
          <div className="ml-auto flex items-center gap-3">
            <Switch label="Active" labelHidden checked={draft.active} onChange={changeActive} />
            <IconButton
              icon="terminal"
              iconSize={14}
              label="Terminal Agents"
              title="Terminal Agents"
              pressed={showingTerminalAgents}
              className="cursor-pointer text-ink/50 hover:text-ink aria-pressed:bg-ink/9 aria-pressed:text-ink"
              onClick={() => setShowingTerminalAgents((showing) => !showing)}
            />
            <IconButton
              icon={running ? 'stop' : 'play'}
              iconSize={14}
              label={running ? 'Stop' : 'Run'}
              title={running ? 'Stop' : 'Run'}
              disabled={form.busy}
              className="cursor-pointer text-ink/50 hover:text-ink disabled:cursor-default disabled:opacity-50"
              onClick={() =>
                form.run(async () => (running ? await onStop(draft.name) : ((!saved || edited ? await save() : null) ?? (await onRun(draft.name)))))
              }
            />
            <IconButton
              icon="trash"
              iconSize={14}
              label="Delete Automation"
              title="Delete Automation"
              className="cursor-pointer text-danger/70 hover:bg-danger/10 hover:text-danger"
              onClick={() => setConfirmingDelete(true)}
            />
          </div>
        </div>
        {automation.problem && <Failure message={automation.problem} />}
        <Notice
          message={
            changedElsewhere ? "This automation's file changed since you began editing it. Your next change writes your version over it." : null
          }
          onDismiss={dismissChangedElsewhere}
        />
        <Failure message={form.refusal} />

        <div className="flex min-h-[24rem] flex-1">
          {showingTerminalAgents ? (
            <AutomationTerminalAgents latestRun={latestRun} />
          ) : (
            <AutomationDiagram
              nodes={draft.nodes}
              addSections={[
                { heading: 'Trigger', actions: addTriggerActions((trigger) => add('trigger', { trigger }, false)) },
                {
                  heading: 'Step',
                  actions: [
                    {
                      id: 'agent',
                      label: 'Agent',
                      icon: 'workflow',
                      // A step names a saved agent, and one naming none is refused.
                      disabled: agents.length === 0,
                      onSelect: () => add('agent', { agent: agents[0] ?? '' }, true),
                    },
                  ],
                },
              ]}
              latestRun={latestRun}
              agents={agents}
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
          title={`Delete ${automation.name}?`}
          description={saved ? `Removes automations/${automation.name}.md.` : 'This automation is not saved yet.'}
          confirmLabel="Delete Automation"
          phraseToType={automation.name}
          onConfirm={() => {
            cancelAutosave()
            void form.run(() => onDelete(automation.name))
          }}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </>
  )
}
