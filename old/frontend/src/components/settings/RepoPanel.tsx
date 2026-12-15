'use client'

import { useRouter } from 'next/navigation'
import { useEffect, useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { Button } from '@/components/core/form/Button'
import { Caption, Hint } from '@/components/core/form/Caption'
import { Failure } from '@/components/core/form/Failure'
import { Select } from '@/components/core/menu/Select'
import { FormColumn } from '@/components/core/form/FormColumn'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { messageOf } from '@/utils/core/Errors'
import { repoRoot } from '@/utils/doc/Roots'
import { repoSectionId, settingsUrlOf } from '@/utils/settings/Sections'
import type { Refusal } from '@/types/Refusal'
import type { RepoDetails } from '@/types/Repo'
import { Group } from './Layout'
import { RenameForm } from './RenameForm'

const MONO = 'font-normal break-all text-ink-soft [font-family:ui-monospace,monospace]'

export function RepoPanel({ name }: { name: string }) {
  const workspace = useWorkspace()
  const router = useRouter()
  const [details, setDetails] = useState<RepoDetails | null>(null)
  const [readFailure, setReadFailure] = useState<string | null>(null)
  const [localBranches, setLocalBranches] = useState<string[]>([])
  const [defaultBranchRefusal, setDefaultBranchRefusal] = useState<Refusal>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)

  const readDetails = () =>
    workspace
      .repoDetails(name)
      .then(async (found) => {
        setDetails(found)
        setReadFailure(null)
        if (!found.isRepository) return
        const { branches } = await workspace.branches(repoRoot(name))
        setLocalBranches(branches.filter((branch) => !branch.remoteOnly && !branch.detached).map((branch) => branch.name))
      })
      .catch((error) => {
        setDetails(null)
        setReadFailure(messageOf(error))
      })

  useEffect(() => void readDetails(), [name])

  const chooseDefaultBranch = async (branch: string) => {
    const refusal = await workspace.setDefaultBranch(name, branch)
    setDefaultBranchRefusal(refusal)
    if (refusal === null) await readDetails()
  }

  const rename = async (to: string) => {
    const refusal = await workspace.renameRepo(name, to)
    if (refusal === null) router.replace(settingsUrlOf('project', repoSectionId(to)))
    return refusal
  }

  return (
    <FormColumn>
      <RenameForm name={name} placeholder="api" onRename={rename} />
      <Failure message={readFailure} />

      {details && !details.isRepository && <Hint>Not a git repo.</Hint>}
      {details?.isRepository && (
        <>
          <Caption name="Origin">
            <span className={MONO}>{details.remoteUrl ?? 'None'}</span>
          </Caption>
          <Caption name="Default Branch" hint="New branches start from it.">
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
        <Hint>Deletes the repo and its worktrees from disk.</Hint>
        <Button danger onClick={() => setConfirmingDelete(true)}>
          Delete Repo
        </Button>
      </Group>

      {confirmingDelete && (
        <DeleteConfirm
          title={`Delete ${name}?`}
          description="Deletes the repo and its worktrees from disk."
          confirmLabel="Delete Repo"
          phraseToType={name}
          onConfirm={() => workspace.removeRepo(name)}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </FormColumn>
  )
}
