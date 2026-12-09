'use client'

import { useRouter } from 'next/navigation'
import { useEffect, useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { Select } from '@/components/core/menu/Select'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { repoRoot } from '@/types/Doc'
import type { Refusal } from '@/types/Refusal'
import type { RepoDetails } from '@/types/Repo'
import { Caption, Group, Hint, Panel } from './Layout'
import { RenameForm } from './RenameForm'

const MONO = 'font-normal break-all text-ink-soft [font-family:ui-monospace,monospace]'

export const repoSectionId = (name: string) => `repo:${name}`

export function RepoPanel({ name }: { name: string }) {
  const workspace = useWorkspace()
  const router = useRouter()
  const [details, setDetails] = useState<RepoDetails | null>(null)
  const [localBranches, setLocalBranches] = useState<string[]>([])
  const [defaultBranchRefusal, setDefaultBranchRefusal] = useState<Refusal>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)

  const readDetails = () =>
    workspace
      .repoDetails(name)
      .then(async (found) => {
        setDetails(found)
        if (!found.isRepository) return
        const { branches } = await workspace.branches(repoRoot(name))
        setLocalBranches(branches.filter((branch) => !branch.remoteOnly && !branch.detached).map((branch) => branch.name))
      })
      .catch(() => setDetails(null))

  useEffect(() => void readDetails(), [name])

  const chooseDefaultBranch = async (branch: string) => {
    const refusal = await workspace.setDefaultBranch(name, branch)
    setDefaultBranchRefusal(refusal)
    if (refusal === null) await readDetails()
  }

  const rename = async (to: string) => {
    const refusal = await workspace.renameRepo(name, to)
    if (refusal === null) router.replace(`/settings?section=${repoSectionId(to)}`)
    return refusal
  }

  return (
    <Panel>
      <RenameForm name={name} placeholder="api" onRename={rename} />

      {details && !details.isRepository && <Hint>A plain folder, with no git.</Hint>}
      {details?.isRepository && (
        <>
          <Caption name="Origin">
            <span className={MONO}>{details.remoteUrl ?? 'None'}</span>
          </Caption>
          <Caption name="Default Branch" hint="New branches are cut from it, and its checkout leads the repo in the sidebar.">
            <div className="max-w-80">
              <Select
                label="Default Branch"
                value={details.defaultBranch ?? ''}
                options={localBranches.map((branch) => ({ value: branch, label: branch }))}
                onChange={(branch) => void chooseDefaultBranch(branch)}
              />
            </div>
            <Failure message={defaultBranchRefusal} />
          </Caption>
        </>
      )}

      <Group legend="Danger Zone" danger>
        <Hint>The repo is deleted from disk, with every worktree of it.</Hint>
        <Button danger onClick={() => setConfirmingDelete(true)}>
          Delete Repo
        </Button>
      </Group>

      {confirmingDelete && (
        <DeleteConfirm
          title={`Delete ${name}?`}
          description="The repo and every file in it are removed from the project."
          confirmLabel="Delete Repo"
          phraseToType={name}
          onConfirm={() => workspace.removeRepo(name)}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </Panel>
  )
}
