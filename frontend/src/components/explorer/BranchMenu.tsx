'use client'

import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Icon } from '@/components/core/icon/Icon'
import { Menu, type MenuAction, type MenuSection } from '@/components/core/menu/Menu'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Branch, BranchList } from '@/types/Branch'
import type { DocRoot } from '@/types/Doc'

const ANCHOR =
  'flex h-row min-w-0 max-w-56 shrink cursor-default items-center gap-[0.35rem] rounded-sm border border-ink/10 px-[0.5rem] text-xs font-medium text-ink/60 hover:border-ink/20 hover:bg-raised hover:text-ink data-[state=open]:border-ink/20 data-[state=open]:bg-raised data-[state=open]:text-ink'

function marksOf(branch: Branch): string[] {
  return [
    branch.detached && 'detached',
    branch.locked && 'locked',
    branch.outside && 'outside',
    branch.prunable && 'missing',
    branch.remoteOnly && 'on origin',
  ].filter((mark): mark is string => Boolean(mark))
}

const labelOf = (branch: Branch) => [branch.name, ...marksOf(branch)].join(' · ')

interface BranchMenuProps {
  root: DocRoot
  // What the open checkout is on; empty for a detached HEAD.
  branch: string
}

export function BranchMenu({ root, branch }: BranchMenuProps) {
  const workspace = useWorkspace()
  const [list, setList] = useState<BranchList | null>(null)
  const [creating, setCreating] = useState(false)

  const load = () =>
    workspace
      .branches(root)
      .then(setList)
      .catch(() => setList({ branches: [], open: [] }))

  const opening = (one: Branch): MenuAction => ({
    id: one.name,
    label: labelOf(one),
    icon: 'branch',
    selected: one.name === branch,
    onSelect: () => void workspace.openBranch(root, one.name),
  })

  const branches = list?.branches ?? []
  const sections: MenuSection[] =
    list === null
      ? [{ actions: [{ id: 'loading', label: 'Reading Branches', icon: 'branch', disabled: true, onSelect: () => {} }] }]
      : [
          { actions: [...branches.filter((one) => one.checkedOut), ...branches.filter((one) => !one.checkedOut)].map(opening) },
          { actions: [{ id: 'new-branch', label: 'New Branch', icon: 'plus', onSelect: () => setCreating(true) }] },
        ]

  return (
    <span className="flex min-w-0">
      <Menu
        label="Branches"
        align="end"
        anchorLabel={`Branch ${branch || 'detached'}`}
        anchorClass={ANCHOR}
        sections={sections}
        onOpenChange={(open) => {
          if (open) void load()
          else setList(null)
        }}
      >
        <Icon name="branch" size={12} className="shrink-0 opacity-75" />
        <span className="truncate">{branch || 'detached'}</span>
        <Icon name="chevrons-up-down" size={12} className="shrink-0 opacity-75" />
      </Menu>
      {creating && (
        <NamePrompt
          title="New Branch"
          confirmLabel="Create Branch"
          placeholder="feature/login"
          mono
          onSubmit={(name) => workspace.createBranch(root, name)}
          onClose={() => setCreating(false)}
        />
      )}
    </span>
  )
}
