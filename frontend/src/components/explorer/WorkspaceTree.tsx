'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { repoOf, worktreeBranchOf, type DocRef, type DocRoot } from '@/types/Doc'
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
  const [closingWorktree, setClosingWorktree] = useState<DocRoot | null>(null)

  function onCommand(command: TreeCommand, ref: DocRef) {
    if (command === 'rename') workspace.startRename(ref)
    else if (command === 'terminal') tabs.open((current) => ({ kind: 'terminal', id: nextTerminalId(current), root: ref.root }))
    else if (command === 'close-worktree') setClosingWorktree(ref.root)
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
      {workspace.failure && (
        <p className="m-0 px-[0.4rem] text-xs text-danger" role="alert">
          {workspace.failure}
        </p>
      )}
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
      {closingWorktree && (
        <DeleteConfirm
          title={`Close ${repoOf(closingWorktree)} · ${worktreeBranchOf(closingWorktree)}?`}
          description="Its checkout is removed from disk. The branch and its commits stay, and opening it again makes a new checkout. Git refuses if it has changes not yet committed."
          confirmLabel="Close Worktree"
          phraseToType={worktreeBranchOf(closingWorktree) ?? ''}
          onConfirm={() => workspace.closeWorktree(closingWorktree)}
          onClose={() => setClosingWorktree(null)}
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
