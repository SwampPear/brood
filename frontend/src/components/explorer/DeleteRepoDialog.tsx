'use client'

import { DeleteConfirm } from '@/components/dialog/DeleteConfirm'
import { useTree } from '@/hooks/explorer/useTree'
import { useTabs } from '@/hooks/tabs/useTabs'
import { usePanels } from '@/hooks/terminal/usePanels'
import { deleteRepo } from '@/utils/explorer/Repos'
import { repoOf } from '@/utils/explorer/Roots'

interface DeleteRepoDialogProps {
  project: string
  repo: string
  onClose: () => void
}

// Deletes a repo once its name is typed. The tabs and the bottom terminals of its checkouts go with it.
export function DeleteRepoDialog({ project, repo, onClose }: DeleteRepoDialogProps) {
  const { roots } = useTree()
  const tabs = useTabs()
  const panels = usePanels()
  const checkouts = roots.filter((tree) => repoOf(tree.root) === repo)
  const worktrees = checkouts.length - 1
  const taken = worktrees > 0 ? ` and its ${worktrees === 1 ? 'worktree' : `${worktrees} worktrees`}` : ''
  return (
    <DeleteConfirm
      name={repo}
      description={`This permanently deletes the repo${taken} from disk, with any work not pushed, and ends the terminals in it. A remote is left as it is. It can’t be undone.`}
      confirmLabel="Delete Repo"
      onDelete={async () => {
        await deleteRepo(project, repo)
        for (const { root } of checkouts) {
          tabs.checkoutDeleted(root)
          panels.checkoutDeleted(root)
        }
      }}
      onClose={onClose}
    />
  )
}
