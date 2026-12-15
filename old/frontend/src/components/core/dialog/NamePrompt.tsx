'use client'

import { useState, type ComponentProps } from 'react'
import { Button } from '@/components/core/form/Button'
import { NameField } from '@/components/core/form/NameField'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { Refusal } from '@/types/Refusal'
import { Modal } from './Modal'

interface NamePromptProps {
  title: string
  confirmLabel: string
  description?: string
  placeholder: string
  initialValue?: string
  // Lets the prompt be answered with nothing, where nothing means something, such as going back to a default.
  allowEmpty?: boolean
  fieldLabel?: string
  fieldLabelHidden?: boolean
  mono?: boolean
  secret?: boolean
  size?: ComponentProps<typeof Modal>['size']
  onSubmit: (name: string) => Promise<Refusal>
  // Left out, the prompt must be answered: no cancel, no escape, no click-away.
  onClose?: () => void
}

export function NamePrompt({
  title,
  confirmLabel,
  description,
  placeholder,
  initialValue = '',
  allowEmpty = false,
  fieldLabel,
  fieldLabelHidden,
  mono,
  secret,
  size = 'small',
  onSubmit,
  onClose,
}: NamePromptProps) {
  const [name, setName] = useState(initialValue)
  const form = useRefusableSubmit(onClose)

  return (
    <Modal
      title={title}
      description={description}
      size={size}
      onClose={onClose}
      footer={
        <>
          <Button form="name-prompt" disabled={(!allowEmpty && !name.trim()) || form.busy}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      <form id="name-prompt" onSubmit={form.onFormSubmit(() => onSubmit(name.trim()))}>
        <NameField
          value={name}
          onChange={form.changing(setName)}
          refusal={form.refusal}
          placeholder={placeholder}
          label={fieldLabel}
          labelHidden={fieldLabelHidden}
          mono={mono}
          secret={secret}
          required={!allowEmpty}
        />
      </form>
    </Modal>
  )
}
