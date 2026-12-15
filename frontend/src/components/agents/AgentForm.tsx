'use client'

import { useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { Caption } from '@/components/core/form/Caption'
import { EditableTitle } from '@/components/core/form/EditableTitle'
import { Failure } from '@/components/core/form/Failure'
import { Notice } from '@/components/core/form/Notice'
import { TextArea } from '@/components/core/form/TextArea'
import { Select } from '@/components/core/menu/Select'
import { IconButton } from '@/components/core/surface/IconButton'
import { FormColumn } from '@/components/core/form/FormColumn'
import { terminalAgentLookOf } from '@/components/terminal/TerminalAgentLooks'
import { useFileDraft } from '@/hooks/core/useFileDraft'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { DECISION_TYPE, type Agent, type AgentRun } from '@/types/Agent'
import type { Refusal } from '@/types/Refusal'

interface AgentFormProps {
  agent: Agent
  // A draft has no file yet: deleting it only drops it from the page.
  saved: boolean
  runs: AgentRun[]
  onSave: (agent: Agent) => Promise<Refusal>
  onRename: (name: string) => Promise<Refusal>
  onRun: (name: string) => Promise<Refusal>
  // Ends the run whose shell is the session named.
  onStop: (session: string) => Promise<Refusal>
  onDelete: (name: string) => Promise<Refusal>
}

// The server trims the instructions it saves, and the name is renamed apart, so neither is a change.
const comparable = (one: Agent) =>
  JSON.stringify({ ...one, name: undefined, model: one.model || undefined, instructions: one.instructions.trim(), problem: undefined })

export function AgentForm({ agent, saved, runs, onSave, onRename, onRun, onStop, onDelete }: AgentFormProps) {
  const workspace = useWorkspace()
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const form = useRefusableSubmit()
  const { draft, setDraft, edited, save, cancelAutosave, changedElsewhere, dismissChangedElsewhere } = useFileDraft({
    file: agent,
    comparable,
    onSave,
    busy: form.busy,
    run: form.run,
  })
  const change = form.changing((next: Partial<Agent>) => setDraft((current) => ({ ...current, ...next })))
  const running = runs.find((run) => run.outcome === 'running')

  const decides = draft.type === DECISION_TYPE
  // A decision is picked where a terminal agent is, since the decision model answers it in place of one.
  const terminalAgentOptions = [
    ...workspace.terminalAgents.map((terminalAgent) => ({ value: terminalAgent.id, ...terminalAgentLookOf(terminalAgent.id) })),
    { value: DECISION_TYPE, label: 'Decision Model', icon: 'branch' as const },
  ]
  const model = draft.model ?? ''
  const offeredModels = workspace.terminalAgents.find((terminalAgent) => terminalAgent.id === draft.terminalAgent)?.models ?? []
  // A file written by hand can name a model that is not offered, which stays chosen.
  const models = !model || offeredModels.includes(model) ? offeredModels : [...offeredModels, model]
  const modelOptions = [{ value: '', label: 'Default' }, ...models.map((one) => ({ value: one, label: one }))]

  return (
    <FormColumn>
      <form className="flex flex-col gap-5" onSubmit={form.onFormSubmit(save)}>
        <div className="flex flex-wrap items-center gap-4">
          <EditableTitle value={agent.name} label="Agent" onRename={onRename} />
          <div className="ml-auto flex items-center gap-3">
            {!decides && (
              <IconButton
                icon={running ? 'stop' : 'play'}
                iconSize={14}
                label={running ? 'Stop' : 'Run'}
                title={running ? 'Stop' : 'Run'}
                disabled={form.busy}
                className="cursor-pointer text-ink/50 hover:text-ink disabled:cursor-default disabled:opacity-50"
                onClick={() =>
                  form.run(async () =>
                    running ? await onStop(running.session) : ((!saved || edited ? await save() : null) ?? (await onRun(draft.name))),
                  )
                }
              />
            )}
            <IconButton
              icon="trash"
              iconSize={14}
              label="Delete Agent"
              title="Delete Agent"
              className="cursor-pointer text-danger/70 hover:bg-danger/10 hover:text-danger"
              onClick={() => setConfirmingDelete(true)}
            />
          </div>
        </div>
        {agent.problem && <Failure message={agent.problem} />}
        <Notice
          message={changedElsewhere ? "This agent's file changed since you began editing it. Your next change writes your version over it." : null}
          onDismiss={dismissChangedElsewhere}
        />

        <Caption name="Instructions">
          <TextArea
            label="Instructions"
            labelHidden
            value={draft.instructions}
            onChange={(instructions) => change({ instructions })}
            placeholder={
              decides ? 'How to choose which of the steps after it an automation goes on to.' : 'What the terminal agent should do when this runs.'
            }
            footer={
              <>
                <Select
                  compact
                  label="Terminal Agent"
                  value={decides ? DECISION_TYPE : draft.terminalAgent}
                  options={terminalAgentOptions}
                  onChange={(chosen) =>
                    change(
                      chosen === DECISION_TYPE
                        ? { type: DECISION_TYPE, terminalAgent: '', model: '' }
                        : { type: undefined, terminalAgent: chosen, model: '' },
                    )
                  }
                />
                {models.length > 0 && (
                  <Select compact label="Model" value={model} options={modelOptions} onChange={(chosen) => change({ model: chosen })} />
                )}
              </>
            }
          />
        </Caption>

        <Failure message={form.refusal} />
      </form>

      {confirmingDelete && (
        <DeleteConfirm
          title={`Delete ${agent.name}?`}
          description={saved ? `Removes agents/${agent.name}.md.` : 'This agent is not saved yet.'}
          confirmLabel="Delete Agent"
          phraseToType={agent.name}
          onConfirm={() => {
            cancelAutosave()
            void form.run(() => onDelete(agent.name))
          }}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </FormColumn>
  )
}
