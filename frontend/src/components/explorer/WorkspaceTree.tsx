'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { Failure } from '@/components/core/form/Failure'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { repoOf, type DocRef, worktreeBranchOf, type DocRoot } from '@/types/Doc'
import { basename } from '@/utils/Path'
import { nextTerminalId } from '@/utils/Tabs'
import { CreateRepoDialog } from './CreateRepoDialog'
import { Explorer, type TreeCommand } from './Explorer'

interface PendingDelete {
  ref: DocRef
  repo: boolean
}

export function WorkspaceTree() {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const shownTab = tabs.tabs.find((tab) => tab.id === tabs.activeId)
  const shownDoc = shownTab?.kind === 'doc' ? shownTab : null
  const [pendingDelete, setPendingDelete] = useState<PendingDelete | null>(null)
  const [creatingRepo, setCreatingRepo] = useState(false)
  const [deletingWorktree, setDeletingWorktree] = useState<DocRoot | null>(null)

  function onCommand(command: TreeCommand, ref: DocRef) {
    if (command === 'rename') workspace.startRename(ref)
    else if (command === 'terminal') tabs.open((current) => ({ kind: 'terminal', id: nextTerminalId(current), root: ref.root }))
    else if (command === 'close-worktree') workspace.closeWorktree(ref.root)
    else if (command === 'delete-worktree') setDeletingWorktree(ref.root)
    else setPendingDelete({ ref, repo: command === 'delete-repo' })
  }

  const deletingName = pendingDelete ? (pendingDelete.repo ? repoOf(pendingDelete.ref.root) : basename(pendingDelete.ref.path)) : ''

  return (
    <>
      <Explorer
        key={workspace.active?.name}
        roots={workspace.roots}
        current={shownDoc}
        onOpen={tabs.openDoc}
        onCreate={workspace.create}
        onCommand={onCommand}
        onCreateRepo={() => setCreatingRepo(true)}
        onMove={workspace.move}
        isTaken={workspace.isTaken}
        pendingRename={workspace.renaming}
        onRename={workspace.rename}
      />
      <Failure message={workspace.failure} className="px-[0.4rem] text-xs" />
      {creatingRepo && <CreateRepoDialog onSubmit={workspace.createRepo} onClose={() => setCreatingRepo(false)} />}
      {pendingDelete?.repo && (
        <DeleteConfirm
          title={`Delete ${deletingName}?`}
          description="The repo and every file in it are removed from the project."
          confirmLabel="Delete Repo"
          phraseToType={deletingName}
          onConfirm={() => workspace.removeRepo(pendingDelete.ref.root)}
          onClose={() => setPendingDelete(null)}
        />
      )}
      {deletingWorktree && (
        <DeleteConfirm
          title={`Delete ${worktreeBranchOf(deletingWorktree)}?`}
          description="The worktree's folder and its branch are deleted, with every commit only on that branch. Git refuses if the worktree has changes not yet committed."
          confirmLabel="Delete Worktree"
          phraseToType={worktreeBranchOf(deletingWorktree) ?? ''}
          onConfirm={() => workspace.deleteWorktree(deletingWorktree)}
          onClose={() => setDeletingWorktree(null)}
        />
      )}
      {pendingDelete && !pendingDelete.repo && (
        <Confirm
          title={`Delete ${deletingName}?`}
          description={`${pendingDelete.ref.path} is removed.`}
          confirmLabel="Delete"
          onConfirm={() => workspace.remove(pendingDelete.ref)}
          onClose={() => setPendingDelete(null)}
        >
          This deletes it from disk, and it cannot be brought back.
        </Confirm>
      )}
    </>
  )
}
