'use client'

import { useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { EditableTitle } from '@/components/core/form/EditableTitle'
import { Failure } from '@/components/core/form/Failure'
import { Notice } from '@/components/core/form/Notice'
import { Switch } from '@/components/core/form/Switch'
import { TextArea } from '@/components/core/form/TextArea'
import { Icon } from '@/components/core/icon/Icon'
import { Select } from '@/components/core/menu/Select'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import { Caption, Panel } from '@/components/settings/Layout'
import { TriggerList } from './TriggerList'
import { terminalAgentLookOf } from '@/components/terminal/TerminalAgentLooks'
import { useAutosave } from '@/hooks/core/useAutosave'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Automation, AutomationRun } from '@/types/Automation'
import type { Refusal } from '@/types/Refusal'
import { cx } from '@/utils/Cx'

interface AutomationFormProps {
  automation: Automation
  // A draft has no file yet: deleting it only drops it from the page.
  saved: boolean
  runs: AutomationRun[]
  onSave: (automation: Automation) => Promise<Refusal>
  onRename: (name: string) => Promise<Refusal>
  onRun: (name: string) => Promise<Refusal>
  // Ends the run whose shell is the session named.
  onStop: (session: string) => Promise<Refusal>
  onDelete: (name: string) => Promise<Refusal>
}

export function AutomationForm({ automation, saved, runs, onSave, onRename, onRun, onStop, onDelete }: AutomationFormProps) {
  const workspace = useWorkspace()
  const [drafted, setDraft] = useState(automation)
  // The saved automation the draft began from, so a change to its file made elsewhere can be told from one made here.
  const [base, setBase] = useState(automation)
  const [changedElsewhere, setChangedElsewhere] = useState(false)
  // The draft last sent to be saved, so one refused is not sent again as it stands, and the file changing to it is not taken for a change made elsewhere.
  const [sent, setSent] = useState<string | null>(null)
  // The name is renamed apart from the draft, at once, so the draft takes whatever it is now.
  const draft = { ...drafted, name: automation.name }
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const form = useRefusableSubmit()
  const change = form.changing((next: Partial<Automation>) => setDraft((current) => ({ ...current, ...next })))
  // The server trims the instructions it saves, and the name is renamed apart, so neither is a change.
  const comparable = (one: Automation) =>
    JSON.stringify({ ...one, name: undefined, model: one.model || undefined, instructions: one.instructions.trim(), problem: undefined })
  const edited = comparable(draft) !== comparable(automation)
  const save = () => {
    setSent(comparable(draft))
    return onSave(draft)
  }
  const autosave = useAutosave(edited && !form.busy && comparable(draft) !== sent ? comparable(draft) : null, () => void form.run(save))

  // A file changed elsewhere, by hand or by an agent, is taken into a draft with nothing unsaved; a draft with changes of its own keeps them and is warned that its next save writes over the file.
  if (comparable(automation) !== comparable(base)) {
    setBase(automation)
    const adopt = comparable(drafted) === comparable(base) || comparable(drafted) === comparable(automation)
    if (adopt) setDraft(automation)
    setChangedElsewhere(!adopt && comparable(automation) !== sent)
  }
  const running = runs.find((run) => run.outcome === 'running')

  const terminalAgentOptions = workspace.terminalAgents.map((terminalAgent) => ({
    value: terminalAgent.id,
    ...terminalAgentLookOf(terminalAgent.id),
  }))
  const model = draft.model ?? ''
  const offeredModels = workspace.terminalAgents.find((terminalAgent) => terminalAgent.id === draft.agent)?.models ?? []
  // A file written by hand can name a model that is not offered, which stays chosen.
  const models = !model || offeredModels.includes(model) ? offeredModels : [...offeredModels, model]
  const modelOptions = [{ value: '', label: 'Default' }, ...models.map((one) => ({ value: one, label: one }))]

  return (
    <Panel>
      <form className="flex flex-col gap-5" onSubmit={form.onFormSubmit(save)}>
        <div className="flex flex-wrap items-center gap-4">
          <EditableTitle value={automation.name} label="Automation" onRename={onRename} />
          <div className="ml-auto flex items-center gap-3">
            <Switch label="Active" labelHidden checked={draft.active} onChange={(active) => change({ active })} />
            <button
              type="button"
              aria-label={running ? 'Stop' : 'Run'}
              title={running ? 'Stop' : 'Run'}
              disabled={form.busy}
              className={cx(ICON_BUTTON, 'ml-0! cursor-pointer text-ink/50 hover:text-ink disabled:cursor-default disabled:opacity-50')}
              onClick={() =>
                form.run(async () =>
                  running ? await onStop(running.session) : ((!saved || edited ? await save() : null) ?? (await onRun(draft.name))),
                )
              }
            >
              <Icon name={running ? 'stop' : 'play'} size={14} />
            </button>
            <button
              type="button"
              aria-label="Delete Automation"
              title="Delete Automation"
              className={cx(ICON_BUTTON, 'ml-0! cursor-pointer text-danger/70 hover:bg-danger/10 hover:text-danger')}
              onClick={() => setConfirmingDelete(true)}
            >
              <Icon name="trash" size={14} />
            </button>
          </div>
        </div>
        {automation.problem && <Failure message={automation.problem} />}
        <Notice
          message={
            changedElsewhere ? "This automation's file changed since you began editing it. Your next change writes your version over it." : null
          }
          onDismiss={() => setChangedElsewhere(false)}
        />

        <Caption name="Triggers">
          <TriggerList triggers={draft.triggers} onChange={(triggers) => change({ triggers })} />
        </Caption>

        <Caption name="Instructions">
          <TextArea
            label="Instructions"
            labelHidden
            value={draft.instructions}
            onChange={(instructions) => change({ instructions })}
            placeholder="What the terminal agent should do when this runs."
            footer={
              <>
                <Select
                  compact
                  label="Terminal Agent"
                  value={draft.agent}
                  options={terminalAgentOptions}
                  onChange={(agent) => change({ agent, model: '' })}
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
          title={`Delete ${automation.name}?`}
          description={saved ? `Removes automations/${automation.name}.md.` : 'This automation is not saved yet.'}
          confirmLabel="Delete Automation"
          phraseToType={automation.name}
          onConfirm={() => {
            autosave.cancel()
            void form.run(() => onDelete(automation.name))
          }}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </Panel>
  )
}
