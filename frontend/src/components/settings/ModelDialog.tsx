'use client'

import { useState } from 'react'
import { Modal } from '@/components/core/dialog/Modal'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { NameField } from '@/components/core/form/NameField'
import { Select } from '@/components/core/menu/Select'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { ModelChoice, ModelHost } from '@/types/Models'
import type { Refusal } from '@/types/Refusal'
import { HOSTS } from '@/utils/settings/ModelHosts'

interface ModelDialogProps {
  title: string
  description: string
  choice: ModelChoice
  // The model each host offers by default for this role, filled in when the host changes.
  defaults: Partial<Record<ModelHost, string>>
  onSubmit: (choice: ModelChoice) => Promise<Refusal>
  onClose: () => void
}

export function ModelDialog({ title, description, choice, defaults, onSubmit, onClose }: ModelDialogProps) {
  const [host, setHost] = useState(choice.host)
  const [model, setModel] = useState(choice.model)
  const form = useRefusableSubmit(onClose)
  const { changing } = form

  const chooseHost = (next: string) => {
    const chosen = next as ModelHost
    setHost(chosen)
    if (defaults[chosen]) setModel(defaults[chosen])
  }

  return (
    <Modal
      title={title}
      description={description}
      size="small"
      onClose={onClose}
      footer={
        <Button form="model-choice" disabled={!model.trim() || form.busy}>
          Save
        </Button>
      }
    >
      <form id="model-choice" className="flex flex-col gap-3" onSubmit={form.onFormSubmit(() => onSubmit({ host, model: model.trim() }))}>
        <div className="flex flex-col gap-[0.3rem] text-ink-faint">
          Host
          <Select label="Host" value={host} options={HOSTS.map(({ id, label }) => ({ value: id, label }))} onChange={changing(chooseHost)} />
        </div>
        <NameField
          value={model}
          onChange={changing(setModel)}
          refusal={null}
          placeholder="anthropic/claude-sonnet-5.5"
          label="Model"
          mono
          autoFocus={false}
        />
        <Failure message={form.refusal} />
      </form>
    </Modal>
  )
}
