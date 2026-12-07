'use client'

import { useState, type FormEvent } from 'react'
import { Button } from '@/components/core/form/Button'
import { NameField } from '@/components/core/form/NameField'
import type { Refusal } from '@/types/Refusal'
import { Modal } from './Modal'

interface NamePromptProps {
  title: string
  confirmLabel: string
  placeholder: string
  onSubmit: (name: string) => Promise<Refusal>
  onClose: () => void
}

export function NamePrompt({ title, confirmLabel, placeholder, onSubmit, onClose }: NamePromptProps) {
  const [name, setName] = useState('')
  const [refusal, setRefusal] = useState<Refusal>(null)
  const [busy, setBusy] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    const refused = await onSubmit(name.trim())
    setBusy(false)
    if (refused) return setRefusal(refused)
    onClose()
  }

  return (
    <Modal
      title={title}
      size="small"
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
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
