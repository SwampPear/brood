'use client'

import { useState, type FormEvent } from 'react'
import { Button } from '@/components/core/Button'
import { Confirm } from '@/components/core/Confirm'
import { Modal } from '@/components/core/Modal'
import type { Refusal } from '@/types/Refusal'
import { ProjectNameField } from './ProjectNameField'

interface ProjectSettingsProps {
  name: string
  onRename: (to: string) => Refusal
  onDelete: () => void
  onClose: () => void
}

export function ProjectSettings({ name, onRename, onDelete, onClose }: ProjectSettingsProps) {
  const [draftName, setDraftName] = useState(name)
  const [refusal, setRefusal] = useState<Refusal>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)

  const submit = (event: FormEvent) => {
    event.preventDefault()
    const refused = onRename(draftName.trim())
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
      title="Project settings"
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
        <ProjectNameField
          value={draftName}
          onChange={(next) => {
            setDraftName(next)
            setRefusal(null)
          }}
          refusal={refusal}
        />
      </form>
    </Modal>
  )
}
