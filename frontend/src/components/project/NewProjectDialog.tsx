'use client'

import { useState } from 'react'
import { Modal } from '@/components/core/dialog/Modal'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { NameField } from '@/components/core/form/NameField'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { Refusal } from '@/types/Refusal'
import { messageOf } from '@/utils/Errors'

interface NewProjectDialogProps {
  // An empty parent makes the project in the projects home.
  onSubmit: (name: string, parent?: string) => Promise<Refusal>
  onChooseFolder: () => Promise<string | null>
  onClose: () => void
}

export function NewProjectDialog({ onSubmit, onChooseFolder, onClose }: NewProjectDialogProps) {
  const [name, setName] = useState('')
  const [parent, setParent] = useState('')
  const form = useRefusableSubmit(onClose)
  const { changing } = form

  const choose = async () => {
    try {
      const chosen = await onChooseFolder()
      if (chosen !== null) changing(setParent)(chosen)
    } catch (error) {
      form.refuse(messageOf(error))
    }
  }

  return (
    <Modal
      title="New Project"
      size="small"
      onClose={onClose}
      footer={
        <Button form="new-project" disabled={!name.trim() || form.busy}>
          Create Project
        </Button>
      }
    >
      <form id="new-project" className="flex flex-col gap-3" onSubmit={form.onFormSubmit(() => onSubmit(name.trim(), parent.trim() || undefined))}>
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
        <Failure message={form.refusal} />
      </form>
    </Modal>
  )
}
