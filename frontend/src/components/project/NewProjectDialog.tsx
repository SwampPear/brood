'use client'

import { useState, type FormEvent } from 'react'
import { Modal } from '@/components/core/dialog/Modal'
import { Button } from '@/components/core/form/Button'
import { NameField } from '@/components/core/form/NameField'
import type { Refusal } from '@/types/Refusal'

interface NewProjectDialogProps {
  // An empty parent makes the project in the projects home.
  onSubmit: (name: string, parent?: string) => Promise<Refusal>
  onChooseFolder: () => Promise<string | null>
  onClose: () => void
}

export function NewProjectDialog({ onSubmit, onChooseFolder, onClose }: NewProjectDialogProps) {
  const [name, setName] = useState('')
  const [parent, setParent] = useState('')
  const [refusal, setRefusal] = useState<Refusal>(null)
  const [busy, setBusy] = useState(false)

  const changing = (set: (value: string) => void) => (value: string) => {
    set(value)
    setRefusal(null)
  }

  const choose = async () => {
    try {
      const chosen = await onChooseFolder()
      if (chosen !== null) changing(setParent)(chosen)
    } catch (error) {
      setRefusal(error instanceof Error ? error.message : String(error))
    }
  }

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setBusy(true)
    try {
      const refused = await onSubmit(name.trim(), parent.trim() || undefined)
      if (refused) return setRefusal(refused)
      onClose()
    } finally {
      setBusy(false)
    }
  }

  return (
    <Modal
      title="New Project"
      size="small"
      onClose={onClose}
      footer={
        <Button form="new-project" disabled={!name.trim() || busy}>
          Create Project
        </Button>
      }
    >
      <form id="new-project" className="flex flex-col gap-3" onSubmit={submit}>
        <NameField value={name} onChange={changing(setName)} refusal={null} placeholder="handbook" />
        <div className="flex flex-col gap-[0.3rem] text-ink-faint">
          <span aria-hidden>Location</span>
          <div className="flex items-center gap-2">
            <div className="min-w-0 flex-1">
              <NameField
                value={parent}
                onChange={changing(setParent)}
                refusal={null}
                placeholder="Projects home"
                label="Location"
                labelHidden
                mono
                autoFocus={false}
                required={false}
              />
            </div>
            <div className="flex">
              <Button onClick={() => void choose()}>Choose…</Button>
            </div>
          </div>
        </div>
        {refusal && (
          <p className="m-0 text-danger" role="alert">
            {refusal}
          </p>
        )}
      </form>
    </Modal>
  )
}
