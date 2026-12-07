'use client'

import { useState, type FormEvent } from 'react'
import { Button } from '@/components/core/Button'
import { Modal } from '@/components/core/Modal'
import type { Refusal } from '@/types/Refusal'
import { ProjectNameField } from './ProjectNameField'

interface NewProjectProps {
  onCreate: (name: string) => Refusal
  onClose: () => void
}

export function NewProject({ onCreate, onClose }: NewProjectProps) {
  const [name, setName] = useState('')
  const [refusal, setRefusal] = useState<Refusal>(null)

  const submit = (event: FormEvent) => {
    event.preventDefault()
    const refused = onCreate(name.trim())
    if (refused) return setRefusal(refused)
    onClose()
  }

  return (
    <Modal
      title="New project"
      description="A project is a set of repos and the settings they share."
      size="small"
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button form="new-project" disabled={!name.trim()}>
            Create Project
          </Button>
        </>
      }
    >
      <form id="new-project" onSubmit={submit}>
        <ProjectNameField
          value={name}
          onChange={(next) => {
            setName(next)
            setRefusal(null)
          }}
          refusal={refusal}
        />
      </form>
    </Modal>
  )
}
