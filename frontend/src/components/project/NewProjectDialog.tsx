'use client'

import { useState } from 'react'
import { Modal } from '@/components/core/dialog/Modal'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { NameField } from '@/components/core/form/NameField'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { Refusal } from '@/types/Refusal'

interface NewProjectDialogProps {
  onSubmit: (name: string) => Promise<Refusal>
  onClose: () => void
}

export function NewProjectDialog({ onSubmit, onClose }: NewProjectDialogProps) {
  const [name, setName] = useState('')
  const form = useRefusableSubmit(onClose)
  const { changing } = form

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
      <form id="new-project" className="flex flex-col gap-3" onSubmit={form.onFormSubmit(() => onSubmit(name.trim()))}>
        <NameField value={name} onChange={changing(setName)} refusal={null} placeholder="handbook" />
        <Failure message={form.refusal} />
      </form>
    </Modal>
  )
}
