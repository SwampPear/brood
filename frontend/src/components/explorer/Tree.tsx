'use client'

import { OptionsMenu } from '@/components/core/OptionsMenu'
import { Failure } from '@/components/form/Failure'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import { usePanels } from '@/hooks/terminal/usePanels'
import type { TreeRoot } from '@/types/Tree'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { menuOf, section } from '@/utils/core/Menus'
import { deleteWorktree } from '@/utils/explorer/Branches'
import { isOwnWorktree } from '@/utils/explorer/Roots'
import { withoutNamed } from '@/utils/explorer/NamedFiles'
import { flatten, type Row } from '@/utils/explorer/Rows'
import { TreeRow } from './TreeRow'

// The rest of the files: the agents and the automations are listed over them.
const filesOf = (tree: TreeRoot) => withoutNamed(AGENT_FILES, withoutNamed(AUTOMATION_FILES, tree))

export function Tree() {
  const { project, roots, error } = useTree()
  const { toggled, toggle } = useToggled()
  const tabs = useTabs()
  const panels = usePanels()
  const deleting = useAttempt()

  const remove = (root: string) =>
    void deleting.attempt(async () => {
      if (project === null) return
      await deleteWorktree(project, root)
      tabs.checkoutDeleted(root)
      panels.checkoutDeleted(root)
    })

  // Not confirmed: git refuses a worktree with changes in it, and the branch is kept.
  const optionsOf = (row: Row) =>
    row.kind === 'checkout' &&
    isOwnWorktree(row.root) && (
      <span className="ml-auto flex" onClick={(event) => event.stopPropagation()} onKeyDown={(event) => event.stopPropagation()}>
        <OptionsMenu
          label={`Options for ${row.name}`}
          sections={menuOf(section({ id: 'delete-worktree', label: 'Delete Worktree', icon: 'trash', onSelect: () => remove(row.root) }))}
        />
      </span>
    )

  function activate(row: Row) {
    if (row.kind === 'file') tabs.openFile(row.root, row.path)
    else if (row.kind === 'checkout' && row.root !== tabs.checkout) {
      tabs.chooseCheckout(row.root)
      if (toggled.has(row.key)) toggle(row.key) // Closed when it was last on show, and opened by being chosen.
    } else toggle(row.key)
  }

  return (
    <>
      <Failure message={deleting.failure ?? error} className="px-pad text-xs" />
      <div role="tree" aria-label="Files" className="flex min-h-0 flex-1 flex-col gap-px overflow-y-auto">
        {flatten(roots.map(filesOf), toggled, tabs.checkout).map((row) => (
          <TreeRow key={row.key} row={row} selected={row.key === tabs.activeId} action={optionsOf(row)} onActivate={() => activate(row)} />
        ))}
      </div>
    </>
  )
}
