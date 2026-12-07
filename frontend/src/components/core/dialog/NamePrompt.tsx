'use client'

import { useState, type FormEvent } from 'react'
import { Button } from '@/components/core/form/Button'
import { NameField } from '@/components/core/form/NameField'
import type { Refusal } from '@/types/Refusal'
import { Modal } from './Modal'

interface NamePromptProps {
  title: string
  confirmLabel: string
  description?: string
  placeholder: string
  onSubmit: (name: string) => Promise<Refusal>
  // Left out, the prompt must be answered: no cancel, no escape, no click-away.
  onClose?: () => void
}

export function NamePrompt({ title, confirmLabel, description, placeholder, onSubmit, onClose }: NamePromptProps) {
  const [name, setName] = useState('')
  const [refusal, setRefusal] = useState<Refusal>(null)
  const [busy, setBusy] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    try {
      const refused = await onSubmit(name.trim())
      if (refused) return setRefusal(refused)
      onClose?.()
    } catch (error) {
      setRefusal(error instanceof Error ? error.message : String(error))
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title={title}
      description={description}
      size="small"
      onClose={onClose}
      footer={
        <>
          {onClose && <Button onClick={onClose}>Cancel</Button>}
          <Button form="name-prompt" disabled={!name.trim() || busy}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      <form id="name-prompt" onSubmit={submit}>
        <NameField
          value={name}
          onChange={(next) => {
            setName(next)
            setRefusal(null)
          }}
          refusal={refusal}
          placeholder={placeholder}
        />
      </form>
    </Modal>
  )
}
