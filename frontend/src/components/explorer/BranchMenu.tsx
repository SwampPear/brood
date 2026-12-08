'use client'

import { useState } from 'react'
import { DeleteConfirm } from '@/components/core/dialog/DeleteConfirm'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Icon } from '@/components/core/icon/Icon'
import { Menu, type MenuAction, type MenuEntry, type MenuSection } from '@/components/core/menu/Menu'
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

const removable = (branch: Branch) => branch.checkedOut && !branch.primary && !branch.outside

interface BranchMenuProps {
  root: DocRoot
  // What the open checkout is on; empty for a detached HEAD.
  branch: string
}

export function BranchMenu({ root, branch }: BranchMenuProps) {
  const workspace = useWorkspace()
  const [list, setList] = useState<BranchList | null>(null)
  const [creating, setCreating] = useState(false)
  const [removing, setRemoving] = useState<Branch | null>(null)

  const load = () =>
    workspace
      .branches(root)
      .then(setList)
      .catch(() => setList({ branches: [], active: '' }))

  const opening = (one: Branch): MenuAction => ({
    id: one.name,
    label: labelOf(one),
    selected: list !== null && one.name === list.active,
    onSelect: () => void workspace.openBranch(root, one.name),
  })

  const branches = list?.branches ?? []
  const removals: MenuEntry[] = branches
    .filter(removable)
    .map((one) => ({ id: `remove-${one.name}`, label: one.name, onSelect: () => setRemoving(one) }))
  const sections: MenuSection[] =
    list === null
      ? [{ actions: [{ id: 'loading', label: 'Reading branches…', disabled: true, onSelect: () => {} }] }]
      : [
          { actions: [...branches.filter((one) => one.checkedOut), ...branches.filter((one) => !one.checkedOut)].map(opening) },
          {
            actions: [
              { id: 'new-branch', label: 'New branch…', icon: 'plus', onSelect: () => setCreating(true) },
              ...(removals.length > 0
                ? [{ id: 'remove', label: 'Remove a checkout', icon: 'close' as const, sections: [{ actions: removals }] }]
                : []),
            ],
          },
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
          title="New branch"
          description={`Cut from ${branch || 'the open checkout'}, into a checkout of its own.`}
          confirmLabel="Create Branch"
          placeholder="feature/login"
          mono
          onSubmit={(name) => workspace.createBranch(root, name)}
          onClose={() => setCreating(false)}
        />
      )}
      {removing && (
        <DeleteConfirm
          title={`Remove the ${removing.name} checkout?`}
          description={`${removing.folder} is removed from disk.`}
          confirmLabel="Remove Checkout"
          phraseToType={removing.name}
          onConfirm={() => void workspace.removeBranch(root, removing.name)}
          onClose={() => setRemoving(null)}
        />
      )}
    </span>
  )
}
