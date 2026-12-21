'use client'

import { useState } from 'react'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { Modal } from './Modal'

interface DeleteConfirmProps {
  name: string // Typed to confirm.
  description: string
  confirmLabel: string
  onDelete: () => Promise<unknown>
  onClose: () => void
}

export function DeleteConfirm({ name, description, confirmLabel, onDelete, onClose }: DeleteConfirmProps) {
  const removal = useAttempt()
  const [typed, setTyped] = useState('')
  const matches = typed === name

  const remove = async () => {
    if (await removal.attempt(onDelete)) onClose()
  }

  return (
    <Modal
      title={`Delete ${name}?`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button danger disabled={!matches || removal.busy} onClick={() => void remove()}>
            {confirmLabel}
          </Button>
        </>
      }
    >
      <form
        className="flex flex-col gap-inset"
        onSubmit={(event) => {
          event.preventDefault()
          if (matches && !removal.busy) void remove()
        }}
      >
        <p className="m-0 text-fg/60">{description}</p>
        <TextField label={`Type ${name} to confirm`} value={typed} onChange={setTyped} placeholder={name} mono />
        <Failure message={removal.failure} />
      </form>
    </Modal>
  )
}
