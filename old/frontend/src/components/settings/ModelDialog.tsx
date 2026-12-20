'use client'

import { useState } from 'react'
import { Modal } from '@/components/dialog/Modal'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { Field } from '@/components/form/Field'
import { Select } from '@/components/form/Select'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import type { ModelChoice, ModelHost } from '@/types/Models'
import { HOST_LOOKS } from '@/utils/settings/Models'

const HOST_OPTIONS = Object.entries(HOST_LOOKS).map(([value, { label }]) => ({ value, label }))

interface ModelDialogProps {
  title: string
  description: string
  choice: ModelChoice
  defaults: Partial<Record<ModelHost, string>> // The model filled in when the host is changed.
  onSubmit: (choice: ModelChoice) => Promise<unknown>
  onClose: () => void
}

export function ModelDialog({ title, description, choice, defaults, onSubmit, onClose }: ModelDialogProps) {
  const [draft, setDraft] = useState(choice)
  const save = useAttempt()
  const model = draft.model.trim()

  const edit = (next: ModelChoice) => {
    save.clear()
    setDraft(next)
  }
  const submit = async () => {
    if (await save.attempt(() => onSubmit({ host: draft.host, model }))) onClose()
  }

  return (
    <Modal
      title={title}
      onClose={onClose}
      footer={
        <Button form="model-choice" disabled={!model || save.busy}>
          Save
        </Button>
      }
    >
      <form
        id="model-choice"
        className="flex flex-col gap-3"
        onSubmit={(event) => {
          event.preventDefault()
          if (!save.busy) void submit()
        }}
      >
        <p className="m-0 text-fg/60">{description}</p>
        <Field label="Host">
          <Select
            label="Host"
            value={draft.host}
            options={HOST_OPTIONS}
            onChange={(host) => edit({ host: host as ModelHost, model: defaults[host as ModelHost] ?? draft.model })}
          />
        </Field>
        <TextField
          label="Model"
          value={draft.model}
          onChange={(next) => edit({ ...draft, model: next })}
          placeholder={defaults[draft.host] ?? 'Model ID, such as provider/model-name'}
          autoFocus={false}
          mono
        />
        <Failure message={save.failure} />
      </form>
    </Modal>
  )
}
