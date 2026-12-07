'use client'

import { useState, type FormEvent } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { Modal } from '@/components/core/dialog/Modal'
import { Button } from '@/components/core/form/Button'
import { NameField } from '@/components/core/form/NameField'
import type { Refusal } from '@/types/Refusal'

interface ProjectSettingsProps {
  name: string
  onRename: (to: string) => Promise<Refusal>
  onDelete: () => void
  onClose: () => void
}

export function ProjectSettings({ name, onRename, onDelete, onClose }: ProjectSettingsProps) {
  const [draftName, setDraftName] = useState(name)
  const [refusal, setRefusal] = useState<Refusal>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    const refused = await onRename(draftName.trim())
    if (refused) return setRefusal(refused)
    onClose()
  }

  if (confirmingDelete)
    return (
      <Confirm
        title={`Delete ${name}?`}
        description={`${name}'s settings and its list of repos are removed.`}
        confirmLabel="Delete Project"
        onConfirm={onDelete}
        onClose={onClose}
      >
        The repos themselves are left alone.
      </Confirm>
    )

  return (
    <Modal
      title="Project Settings"
      size="small"
      onClose={onClose}
      footer={
        <>
          <Button danger onClick={() => setConfirmingDelete(true)}>
            Delete Project
          </Button>
          <span className="flex-1" />
          <Button onClick={onClose}>Cancel</Button>
          <Button form="project-settings" disabled={!draftName.trim()}>
            Save
          </Button>
        </>
      }
    >
      <form id="project-settings" onSubmit={submit}>
        <NameField
          value={draftName}
          onChange={(next) => {
            setDraftName(next)
            setRefusal(null)
          }}
          refusal={refusal}
          placeholder="handbook"
        />
      </form>
    </Modal>
  )
}
