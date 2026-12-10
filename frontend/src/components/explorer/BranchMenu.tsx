'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Icon } from '@/components/core/icon/Icon'
import { Menu, type MenuAction, type MenuSection } from '@/components/core/menu/Menu'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Branch, BranchList } from '@/types/Branch'
import { repoOf, repoRoot, worktreeRoot, type DocRoot } from '@/types/Doc'
import { daysSince, idleFor } from '@/utils/Sleep'

const ANCHOR =
  'flex h-row min-w-0 max-w-56 shrink cursor-default items-center gap-[0.35rem] rounded-sm border border-ink/10 px-[0.5rem] text-xs font-medium text-ink/60 hover:border-ink/20 hover:bg-raised hover:text-ink data-[state=open]:border-ink/20 data-[state=open]:bg-raised data-[state=open]:text-ink'

function marksOf(branch: Branch): string[] {
  return [branch.detached && 'detached', branch.locked && 'locked', branch.outside && 'outside', branch.prunable && 'missing'].filter(
    (mark): mark is string => Boolean(mark),
  )
}

const labelOf = (branch: Branch) => [branch.name, ...marksOf(branch)].join(' · ')

const isWorktree = (branch: Branch) => branch.checkedOut && !branch.primary && !branch.outside

function sleepLabelOf(branch: Branch, now: number): string {
  const idle = branch.lastActivity ? [idleFor(branch.lastActivity, now)] : []
  return [branch.name, ...(branch.blocked ? [branch.blocked] : idle)].join(' · ')
}

function asleepLabelOf(branch: Branch, now: number): string {
  if (branch.gone) return `${branch.name} · branch gone`
  return branch.sleptAt ? `${branch.name} · asleep ${daysSince(branch.sleptAt, now)}d` : `${branch.name} · asleep`
}

interface BranchMenuProps {
  root: DocRoot
  // What the open checkout is on; empty for a detached HEAD.
  branch: string
}

export function BranchMenu({ root, branch }: BranchMenuProps) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const [list, setList] = useState<BranchList | null>(null)
  const [creating, setCreating] = useState(false)
  const [discarding, setDiscarding] = useState<Branch | null>(null)

  const load = () =>
    workspace
      .branches(root)
      .then(setList)
      .catch(() => setList({ branches: [], open: [] }))

  // A branch opened or made here is chosen, so the strip shows its checkout's tabs.
  const checkoutOf = (one: Pick<Branch, 'name' | 'primary'>) => (one.primary ? repoRoot(repoOf(root)) : worktreeRoot(repoOf(root), one.name))
  const openAndChoose = (one: Branch) => void workspace.openBranch(root, one.name).then((opened) => opened && tabs.selectRoot(checkoutOf(one)))

  const opening = (one: Branch): MenuAction => ({
    id: one.name,
    label: labelOf(one),
    icon: 'branch',
    selected: one.name === branch,
    onSelect: () => openAndChoose(one),
  })

  const now = Date.now()
  const branches = (list?.branches ?? []).filter((one) => !one.remoteOnly && !one.asleep && !one.gone)
  const asleep = (list?.branches ?? []).filter((one) => one.asleep)
  const worktrees = branches.filter(isWorktree)
  const dormant = worktrees.filter((one) => one.dormant && !one.blocked)
  const leftOver = (list?.branches ?? []).filter((one) => !one.asleep && (one.setAside !== undefined || one.sleepProblem !== undefined))

  const sleeping: MenuSection = {
    heading: 'Sleep',
    actions: [
      ...worktrees.map(
        (one): MenuAction => ({
          id: `sleep:${one.name}`,
          label: sleepLabelOf(one, now),
          icon: 'moon',
          disabled: Boolean(one.blocked),
          onSelect: () => void workspace.sleepWorktree(root, one.name),
        }),
      ),
      ...(dormant.length > 0
        ? [
            {
              id: 'sleep-dormant',
              label: `Sleep Dormant Worktrees (${dormant.length})`,
              icon: 'moon' as const,
              onSelect: () => void workspace.sleepDormant(root),
            },
          ]
        : []),
    ],
  }
  const asleepSection: MenuSection = {
    heading: 'Asleep',
    actions: asleep.map(
      (one): MenuAction =>
        one.gone
          ? { id: `asleep:${one.name}`, label: asleepLabelOf(one, now), icon: 'trash', danger: true, onSelect: () => setDiscarding(one) }
          : { id: `asleep:${one.name}`, label: asleepLabelOf(one, now), icon: 'moon', onSelect: () => openAndChoose(one) },
    ),
  }
  const leftOverSection: MenuSection = {
    heading: 'Set Aside',
    actions: leftOver.map((one) => ({
      id: `set-aside:${one.name}`,
      label: `${one.name} · ${one.sleepProblem ?? one.setAside?.join(', ')}`,
      icon: 'trash',
      danger: true,
      onSelect: () => setDiscarding(one),
    })),
  }

  const sections: MenuSection[] =
    list === null
      ? [{ actions: [{ id: 'loading', label: 'Reading Branches', icon: 'branch', disabled: true, onSelect: () => {} }] }]
      : [
          { actions: [...branches.filter((one) => one.checkedOut), ...branches.filter((one) => !one.checkedOut)].map(opening) },
          ...[sleeping, asleepSection, leftOverSection].filter((section) => section.actions.length > 0),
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
          onSubmit={async (name) => {
            const refusal = await workspace.createBranch(root, name)
            if (refusal === null) tabs.selectRoot(checkoutOf({ name, primary: false }))
            return refusal
          }}
          onClose={() => setCreating(false)}
        />
      )}
      {discarding && (
        <Confirm
          title={`Discard what was set aside for ${discarding.name}?`}
          description={`${discarding.setAside?.length ? discarding.setAside.join(', ') : 'Its record of sleep'} will be deleted, and cannot be brought back.`}
          confirmLabel="Discard"
          onConfirm={() => void workspace.discardSetAside(root, discarding.name)}
          onClose={() => setDiscarding(null)}
        />
      )}
    </span>
  )
}
