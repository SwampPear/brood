'use client'

import { useId, useState } from 'react'
import { Modal } from '@/components/core/dialog/Modal'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { NameField } from '@/components/core/form/NameField'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { Refusal } from '@/types/Refusal'
import type { RepoCreate, RepoGit } from '@/types/Repo'

const KINDS: { git: RepoGit; label: string; detail: string }[] = [
  { git: 'local', label: 'New repository', detail: 'git init, with a README in its first commit' },
  { git: 'remote', label: 'Clone a remote', detail: 'or start one pointing at an empty remote' },
  { git: 'none', label: 'Plain folder', detail: 'no git, and no branches' },
]

interface CreateRepoDialogProps {
  onSubmit: (repo: RepoCreate) => Promise<Refusal>
  onClose: () => void
}

export function CreateRepoDialog({ onSubmit, onClose }: CreateRepoDialogProps) {
  const [name, setName] = useState('')
  const [git, setGit] = useState<RepoGit>('local')
  const [remoteUrl, setRemoteUrl] = useState('')
  const [branch, setBranch] = useState('')
  const form = useRefusableSubmit(onClose)
  const { changing } = form
  const ids = useId()

  const ready = name.trim() !== '' && (git !== 'remote' || remoteUrl.trim() !== '') && !form.busy

  const submit = form.onFormSubmit(() =>
    onSubmit({
      name: name.trim(),
      git,
      ...(git === 'remote' && { remoteUrl: remoteUrl.trim(), branch: branch.trim() || undefined }),
    }),
  )

  return (
    <Modal
      title="New Repo"
      size="small"
      onClose={onClose}
      footer={
        <>
          <Button form="create-repo" disabled={!ready}>
            {form.busy && git === 'remote' ? 'Cloning…' : 'Create Repo'}
          </Button>
        </>
      }
    >
      <form id="create-repo" className="flex flex-col gap-3" onSubmit={submit}>
        <NameField value={name} onChange={changing(setName)} refusal={null} placeholder="api" />
        <fieldset className="m-0 flex flex-col gap-[0.3rem] border-0 p-0">
          <legend className="mb-[0.3rem] p-0 text-ink-faint">Git</legend>
          {KINDS.map((kind) => (
            <div key={kind.git} className="flex items-baseline gap-2">
              <input
                type="radio"
                id={`${ids}-${kind.git}`}
                name="git"
                value={kind.git}
                checked={git === kind.git}
                onChange={() => changing(setGit)(kind.git)}
                aria-describedby={`${ids}-${kind.git}-detail`}
              />
              <label htmlFor={`${ids}-${kind.git}`} className="cursor-pointer font-medium text-ink">
                {kind.label}
              </label>
              <span id={`${ids}-${kind.git}-detail`} className="truncate text-ink-faint">
                {kind.detail}
              </span>
            </div>
          ))}
        </fieldset>
        {git === 'remote' && (
          <>
            <NameField
              value={remoteUrl}
              onChange={changing(setRemoteUrl)}
              refusal={null}
              placeholder="git@github.com:you/api.git"
              label="Remote URL"
              mono
              autoFocus={false}
            />
            <NameField
              value={branch}
              onChange={changing(setBranch)}
              refusal={null}
              placeholder="main"
              label="Default Branch"
              mono
              autoFocus={false}
              required={false}
            />
          </>
        )}
        <Failure message={form.refusal} />
      </form>
    </Modal>
  )
}
