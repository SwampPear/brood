'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { NameField } from '@/components/core/form/NameField'
import { Select } from '@/components/core/menu/Select'
import { Caption, Group, Hint, Panel } from '@/components/settings/Layout'
import { agentLookOf } from '@/components/terminal/AgentLooks'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Automation, AutomationRun } from '@/types/Automation'
import type { Refusal } from '@/types/Refusal'

interface AutomationFormProps {
  automation: Automation
  // A draft has no file yet: deleting it only drops it from the page.
  saved: boolean
  runs: AutomationRun[]
  onSave: (automation: Automation) => Promise<Refusal>
  onRun: (name: string) => Promise<Refusal>
  onDelete: (name: string) => Promise<Refusal>
  onOpenRun: (run: AutomationRun) => void
}

const when = (at: string) => new Date(at).toLocaleString()

export function AutomationForm({ automation, saved, runs, onSave, onRun, onDelete, onOpenRun }: AutomationFormProps) {
  const workspace = useWorkspace()
  const [draft, setDraft] = useState(automation)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const form = useRefusableSubmit()
  const change = form.changing((next: Partial<Automation>) => setDraft((current) => ({ ...current, ...next })))
  // The server trims the instructions it saves, so space at their ends is no change.
  const comparable = (one: Automation) => JSON.stringify({ ...one, instructions: one.instructions.trim(), problem: undefined })
  const changed = !saved || comparable(draft) !== comparable(automation)
  const running = runs.some((run) => run.outcome === 'running')

  const agentOptions = workspace.agents.map((agent) => ({ value: agent.id, label: agentLookOf(agent.id).label }))

  return (
    <Panel>
      <form className="flex flex-col gap-5" onSubmit={form.onFormSubmit(() => onSave(draft))}>
        <h1 className="m-0 text-base font-semibold">{automation.name}</h1>
        {automation.problem && <Failure message={automation.problem} />}

        <label className="flex items-center gap-2 font-semibold">
          <input type="checkbox" checked={draft.active} onChange={(event) => change({ active: event.target.checked })} />
          Active
        </label>

        <Caption name="Agent">
          <div className="max-w-80 font-normal">
            <Select label="Agent" value={draft.agent} options={agentOptions} onChange={(agent) => change({ agent })} />
          </div>
        </Caption>

        <Caption name="Every" hint="How long after its last run it runs again while active, such as 30m or 24h. Empty runs it only when you ask.">
          <div className="max-w-40 font-normal">
            <NameField
              label="Every"
              labelHidden
              value={draft.every}
              onChange={(every) => change({ every })}
              refusal={null}
              placeholder="24h"
              autoFocus={false}
              required={false}
              mono
            />
          </div>
        </Caption>

        <label className="flex flex-col gap-[0.3rem] font-semibold">
          Instructions
          <textarea
            className="min-h-40 resize-y rounded-sm bg-ink/6 px-[0.4rem] py-[0.3rem] font-normal text-ink outline-none placeholder:text-ink/30 focus:bg-ink/9"
            value={draft.instructions}
            onChange={(event) => change({ instructions: event.target.value })}
            placeholder="What the agent should do when this runs."
          />
        </label>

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
              <span>{run.trigger === 'schedule' ? 'Scheduled' : 'Manual'}</span>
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
