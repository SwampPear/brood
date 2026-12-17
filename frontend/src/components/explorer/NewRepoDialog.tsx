'use client'

import { useState } from 'react'
import { Modal } from '@/components/dialog/Modal'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { Field } from '@/components/form/Field'
import { Select } from '@/components/form/Select'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import type { NewRepo, RepoGit } from '@/utils/explorer/Repos'

const GIT_OPTIONS: { value: RepoGit; label: string }[] = [
  { value: 'local', label: 'New repository' },
  { value: 'remote', label: 'Clone a remote' },
  { value: 'none', label: 'Plain folder' },
]

interface NewRepoDialogProps {
  onSubmit: (repo: NewRepo) => Promise<unknown>
  onClose: () => void
}

export function NewRepoDialog({ onSubmit, onClose }: NewRepoDialogProps) {
  const [draft, setDraft] = useState<NewRepo>({ name: '', git: 'local', remoteUrl: '' })
  const making = useAttempt()
  const name = draft.name.trim()
  const remoteUrl = draft.remoteUrl.trim()
  const ready = name !== '' && (draft.git !== 'remote' || remoteUrl !== '') && !making.busy

  const edit = (next: Partial<NewRepo>) => {
    making.clear()
    setDraft({ ...draft, ...next })
  }
  const submit = async () => {
    if (await making.attempt(() => onSubmit({ name, git: draft.git, remoteUrl }))) onClose()
  }

  return (
    <Modal
      title="New Repo"
      onClose={onClose}
      footer={
        <Button form="new-repo" disabled={!ready}>
          {making.busy && draft.git === 'remote' ? 'Cloning…' : 'Create Repo'}
        </Button>
      }
    >
      <form
        id="new-repo"
        className="flex flex-col gap-3"
        onSubmit={(event) => {
          event.preventDefault()
          if (ready) void submit()
        }}
      >
        <TextField value={draft.name} onChange={(next) => edit({ name: next })} placeholder="api" mono />
        <Field label="Git">
          <Select label="Git" value={draft.git} options={GIT_OPTIONS} onChange={(git) => edit({ git: git as RepoGit })} />
        </Field>
        {draft.git === 'remote' && (
          <TextField
            label="Remote URL"
            value={draft.remoteUrl}
            onChange={(next) => edit({ remoteUrl: next })}
            placeholder="git@github.com:you/api.git"
            autoFocus={false}
            mono
          />
        )}
        <Failure message={making.failure} />
      </form>
    </Modal>
  )
}
