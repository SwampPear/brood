'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { Button } from '@/components/core/form/Button'
import { EditableTitle } from '@/components/core/form/EditableTitle'
import { Failure } from '@/components/core/form/Failure'
import { Notice } from '@/components/core/form/Notice'
import { Switch } from '@/components/core/form/Switch'
import { TextArea } from '@/components/core/form/TextArea'
import { Select } from '@/components/core/menu/Select'
import { Caption, Group, Hint, Panel } from '@/components/settings/Layout'
import { TriggerList } from './TriggerList'
import { agentLookOf } from '@/components/terminal/AgentLooks'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Automation, AutomationRun, RunEvent } from '@/types/Automation'
import type { Refusal } from '@/types/Refusal'

interface AutomationFormProps {
  automation: Automation
  // A draft has no file yet: deleting it only drops it from the page.
  saved: boolean
  runs: AutomationRun[]
  onSave: (automation: Automation) => Promise<Refusal>
  onRename: (name: string) => Promise<Refusal>
  onRun: (name: string) => Promise<Refusal>
  onDelete: (name: string) => Promise<Refusal>
  onOpenRun: (run: AutomationRun) => void
}

const when = (at: string) => new Date(at).toLocaleString()

const causeOf = (event: RunEvent) => (event.kind === 'manual' ? 'Manual' : `Every ${event.subject ?? ''}`)

export function AutomationForm({ automation, saved, runs, onSave, onRename, onRun, onDelete, onOpenRun }: AutomationFormProps) {
  const workspace = useWorkspace()
  const [drafted, setDraft] = useState(automation)
  // The saved automation the draft began from, so a change to its file made elsewhere can be told from one made here.
  const [base, setBase] = useState(automation)
  const [changedElsewhere, setChangedElsewhere] = useState(false)
  // The name is renamed apart from the draft, at once, so the draft takes whatever it is now.
  const draft = { ...drafted, name: automation.name }
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const form = useRefusableSubmit()
  const change = form.changing((next: Partial<Automation>) => setDraft((current) => ({ ...current, ...next })))
  // The server trims the instructions it saves, and the name is renamed apart, so neither is a change.
  const comparable = (one: Automation) => JSON.stringify({ ...one, name: undefined, instructions: one.instructions.trim(), problem: undefined })
  const changed = !saved || comparable(draft) !== comparable(automation)

  // A file changed elsewhere, by hand or by an agent, is taken into a draft with nothing unsaved; a draft with changes of its own keeps them and is warned that saving writes over the file.
  if (comparable(automation) !== comparable(base)) {
    setBase(automation)
    const adopt = comparable(drafted) === comparable(base) || comparable(drafted) === comparable(automation)
    if (adopt) setDraft(automation)
    setChangedElsewhere(!adopt)
  }
  const running = runs.some((run) => run.outcome === 'running')

  const agentOptions = workspace.agents.map((agent) => ({ value: agent.id, label: agentLookOf(agent.id).label }))

  return (
    <Panel>
      <form className="flex flex-col gap-5" onSubmit={form.onFormSubmit(() => onSave(draft))}>
        <EditableTitle value={automation.name} label="Automation" onRename={onRename} />
        {automation.problem && <Failure message={automation.problem} />}
        <Notice
          message={changedElsewhere ? "This automation's file changed since you began editing it. Saving writes your version over it." : null}
          onDismiss={() => setChangedElsewhere(false)}
        />

        <Caption name="Active">
          <Switch label="Active" checked={draft.active} onChange={(active) => change({ active })} />
        </Caption>

        <Caption name="Triggers">
          <TriggerList triggers={draft.triggers} onChange={(triggers) => change({ triggers })} />
        </Caption>

        <Caption name="Instructions">
          <TextArea
            label="Instructions"
            labelHidden
            value={draft.instructions}
            onChange={(instructions) => change({ instructions })}
            placeholder="What the agent should do when this runs."
            footer={
              <div className="w-48 font-normal">
                <Select label="Agent" value={draft.agent} options={agentOptions} onChange={(agent) => change({ agent })} />
              </div>
            }
          />
        </Caption>

        <Failure message={form.refusal} />
        <div className="flex gap-2">
          <Button submit disabled={!changed || form.busy}>
            Save
          </Button>
          <Button
            disabled={running || form.busy}
            onClick={() => form.run(async () => (changed ? await onSave(draft) : null) ?? (await onRun(draft.name)))}
          >
            Run Now
          </Button>
        </div>
      </form>

      <Group legend="Run History">
        {runs.length === 0 && <Hint>No runs yet.</Hint>}
        <ul aria-label="Runs" className="m-0 flex w-full list-none flex-col gap-[0.4rem] p-0">
          {runs.map((run) => (
            <li key={`${run.session}-${run.startedAt}`} className="flex items-center gap-2 font-normal">
              <span className="text-ink-faint tabular-nums">{when(run.startedAt)}</span>
              <span>{causeOf(run.event)}</span>
              <span className="font-semibold">{run.outcome}</span>
              {run.error && <span className="truncate text-danger">{run.error}</span>}
              {run.outcome === 'running' && (
                <span className="ml-auto">
                  <Button onClick={() => onOpenRun(run)}>Open</Button>
                </span>
              )}
            </li>
          ))}
        </ul>
      </Group>

      <Group legend="Danger Zone" danger>
        <Hint>{saved ? `Removes automations/${automation.name}.md.` : 'This automation is not saved yet.'}</Hint>
        <Button danger onClick={() => setConfirmingDelete(true)}>
          Delete Automation…
        </Button>
      </Group>

      {confirmingDelete && (
        <Confirm
          title={`Delete ${automation.name}?`}
          confirmLabel="Delete Automation"
          onConfirm={() => void form.run(() => onDelete(automation.name))}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </Panel>
  )
}
