'use client'

import { useId, useState } from 'react'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { Modal } from './Modal'

interface TextPromptProps {
  title: string
  description?: string
  label?: string
  confirmLabel: string
  initialValue?: string
  placeholder: string
  secret?: boolean
  optional?: boolean // Whether it may be left empty.
  wide?: boolean
  onSubmit: (value: string) => Promise<unknown>
  onClose: () => void
}

// Asks for one line, trimmed, and stays open with why when it is refused.
export function TextPrompt({
  title,
  description,
  label,
  confirmLabel,
  initialValue = '',
  placeholder,
  secret,
  optional = false,
  wide,
  onSubmit,
  onClose,
}: TextPromptProps) {
  const formId = useId()
  const [draft, setDraft] = useState(initialValue)
  const { failure, busy, attempt, clear } = useAttempt()
  const value = draft.trim()

  const submit = async () => {
    if (await attempt(() => onSubmit(value))) onClose()
  }

  return (
    <Modal
      title={title}
      wide={wide}
      onClose={onClose}
      footer={
        <Button form={formId} disabled={(!value && !optional) || busy}>
          {confirmLabel}
        </Button>
      }
    >
      <form
        id={formId}
        className="flex flex-col gap-3"
        onSubmit={(event) => {
          event.preventDefault()
          if (!busy) void submit()
        }}
      >
        {description && <p className="m-0 text-fg/60">{description}</p>}
        <TextField
          label={label}
          value={draft}
          onChange={(next) => {
            clear()
            setDraft(next)
          }}
          placeholder={placeholder}
          secret={secret}
          optional={optional}
          mono
        />
        <Failure message={failure} />
      </form>
    </Modal>
  )
}
