'use client'

import { useState } from 'react'
import { Modal } from '@/components/dialog/Modal'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'

interface NewBranchDialogProps {
  onSubmit: (name: string) => Promise<unknown>
  onClose: () => void
}

export function NewBranchDialog({ onSubmit, onClose }: NewBranchDialogProps) {
  const [draft, setDraft] = useState('')
  const { failure, busy, attempt, clear } = useAttempt()
  const name = draft.trim()

  const create = async () => {
    if (await attempt(() => onSubmit(name))) onClose()
  }

  return (
    <Modal
      title="New Branch"
      onClose={onClose}
      footer={
        <Button form="new-branch" disabled={!name || busy}>
          Create Branch
        </Button>
      }
    >
      <form
        id="new-branch"
        className="flex flex-col gap-3"
        onSubmit={(event) => {
          event.preventDefault()
          if (!busy) void create()
        }}
      >
        <TextField
          value={draft}
          onChange={(next) => {
            clear()
            setDraft(next)
          }}
          placeholder="feature/login"
          mono
        />
        <Failure message={failure} />
      </form>
    </Modal>
  )
}
