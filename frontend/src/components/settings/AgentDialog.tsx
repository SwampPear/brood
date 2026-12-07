'use client'

import { useState, type FormEvent } from 'react'
import { Modal } from '@/components/core/dialog/Modal'
import { Button } from '@/components/core/form/Button'
import type { Refusal } from '@/types/Refusal'

interface AgentDialogProps {
  label: string
  // The line this profile wrote, or empty where it runs the default.
  command: string
  defaultCommand: string
  onSave: (command: string) => Promise<Refusal>
  onClose: () => void
}

export function AgentDialog({ label, command, defaultCommand, onSave, onClose }: AgentDialogProps) {
  const [draft, setDraft] = useState(command)
  const [busy, setBusy] = useState(false)
  const [refusal, setRefusal] = useState<Refusal>(null)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    const refused = await onSave(draft.trim())
    setBusy(false)
    if (refused) setRefusal(refused)
    else onClose()
  }

  return (
    <Modal
      title={`Edit ${label}`}
      size="large"
      description="The line a terminal opened as this agent is handed once its shell has spoken. Leave it empty to run the default."
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button form="edit-agent" disabled={busy}>
            {busy ? 'Saving…' : 'Save'}
          </Button>
        </>
      }
    >
      <form id="edit-agent" className="flex flex-col gap-2" onSubmit={submit}>
        <label className="flex flex-col gap-[0.3rem] text-ink-faint">
          Command
          <input
            autoFocus
            className="rounded-sm bg-ink/6 px-[0.4rem] py-[0.25rem] font-mono text-[0.72rem] text-ink outline-none placeholder:text-ink/30 focus:bg-ink/9"
            aria-label={`${label} command`}
            spellCheck={false}
            placeholder={defaultCommand}
            value={draft}
            onChange={(event) => {
              setDraft(event.target.value)
              setRefusal(null)
            }}
          />
        </label>
        {refusal && (
          <p className="m-0 text-danger" role="alert">
            {refusal}
          </p>
        )}
      </form>
    </Modal>
  )
}
