'use client'

import { useState } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Icon } from '@/components/core/icon/Icon'
import { Menu, type MenuAction, type MenuSection } from '@/components/core/menu/Menu'
import { COMPACT_FIELD } from '@/components/core/menu/Select'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Branch, BranchList } from '@/types/Branch'
import type { DocRoot } from '@/types/Doc'
import { messageOf } from '@/utils/core/Errors'
import { repoOf, repoRoot, worktreeRoot } from '@/utils/doc/Roots'
import { branchLabelOf, isWorktree } from '@/utils/explorer/Branches'
import { asleepLabelOf, sleepLabelOf } from '@/utils/explorer/BranchSleep'

interface BranchMenuProps {
  root: DocRoot
  // What the open checkout is on; empty for a detached HEAD.
  branch: string
}

export function BranchMenu({ root, branch }: BranchMenuProps) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const [list, setList] = useState<BranchList | null>(null)
  const [readFailure, setReadFailure] = useState<string | null>(null)
  const [creating, setCreating] = useState(false)
  const [discarding, setDiscarding] = useState<Branch | null>(null)

  const load = () =>
    workspace
      .branches(root)
      .then(setList)
      .catch((error) => setReadFailure(messageOf(error)))

  // A branch opened or made here is chosen, so the strip shows its checkout's tabs.
  const checkoutOf = (one: Pick<Branch, 'name' | 'primary'>) => (one.primary ? repoRoot(repoOf(root)) : worktreeRoot(repoOf(root), one.name))
  const openAndChoose = (one: Branch) => void workspace.openBranch(root, one.name).then((opened) => opened && tabs.selectRoot(checkoutOf(one)))

  const opening = (one: Branch): MenuAction => ({
    id: one.name,
    label: branchLabelOf(one),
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
      ? [
          {
            actions: [
              {
                id: 'loading',
                label: readFailure ?? 'Reading Branches',
                icon: 'branch',
                danger: readFailure !== null,
                disabled: true,
                onSelect: () => {},
              },
            ],
          },
        ]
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
        anchorClass={COMPACT_FIELD}
        sections={sections}
        onOpenChange={(open) => {
          if (open) void load()
          else {
            setList(null)
            setReadFailure(null)
          }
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
