'use client'

import { useState } from 'react'
import { Modal } from '@/components/dialog/Modal'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'

interface NewProjectDialogProps {
  onSubmit: (name: string, parent: string) => Promise<unknown>
  onChooseFolder: () => Promise<string | null>
  onClose: () => void
}

export function NewProjectDialog({ onSubmit, onChooseFolder, onClose }: NewProjectDialogProps) {
  const [name, setName] = useState('')
  const [parent, setParent] = useState('')
  const { failure, busy, attempt, clear } = useAttempt()

  // Typing into a field takes back the refusal it was shown for.
  const typing = (set: (value: string) => void) => (value: string) => {
    set(value)
    clear()
  }

  const choose = async () => {
    await attempt(async () => {
      const chosen = await onChooseFolder()
      if (chosen !== null) typing(setParent)(chosen)
    })
  }

  const create = async () => {
    if (await attempt(() => onSubmit(name.trim(), parent.trim()))) onClose()
  }

  return (
    <Modal
      title="New Project"
      onClose={onClose}
      footer={
        <Button form="new-project" disabled={!name.trim() || !parent.trim() || busy}>
          Create Project
        </Button>
      }
    >
      <form
        id="new-project"
        className="flex flex-col gap-3"
        onSubmit={(event) => {
          event.preventDefault()
          void create()
        }}
      >
        <TextField value={name} onChange={typing(setName)} placeholder="handbook" />
        <TextField
          label="Location"
          value={parent}
          onChange={typing(setParent)}
          placeholder="/Users/you/Projects"
          mono
          autoFocus={false}
          action={<Button onClick={() => void choose()}>Choose…</Button>}
        />
        <Failure message={failure} />
      </form>
    </Modal>
  )
}
