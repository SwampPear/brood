'use client'

import { useState } from 'react'
import { SELECT_ANCHOR } from '@/components/form/Select'
import { Menu } from '@/components/core/Menu'
import { Icon } from '@/components/icon/Icon'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { Branch } from '@/types/Branch'
import { menuOf, section } from '@/utils/core/Menus'
import { createBranch, openBranch, readBranches } from '@/utils/explorer/Branches'
import { repoOf } from '@/utils/explorer/Roots'
import { NewBranchDialog } from './NewBranchDialog'

// The branch of the checkout on show, and the others of its repo to go to. There is none for a project with no repository.
export function BranchMenu() {
  const { project, checkout, branch } = useTabs()
  const repo = checkout === null ? null : repoOf(checkout)
  if (project === null || checkout === null || repo === null || branch === null) return null
  // Keyed by the repo, so one's branches are never offered for another.
  return <RepoBranches key={`${project} ${repo}`} project={project} repo={repo} checkout={checkout} branch={branch} />
}

interface RepoBranchesProps {
  project: string
  repo: string
  checkout: string
  branch: string // Empty when the checkout is on none.
}

function RepoBranches({ project, repo, checkout, branch }: RepoBranchesProps) {
  const tabs = useTabs()
  const [branches, setBranches] = useState<Branch[]>([])
  const [naming, setNaming] = useState(false)
  const name = branch || 'detached'

  // Read each time the menu opens, since a branch made in a terminal tells nobody. What is refused here is said in the log bar.
  const read = () => void readBranches(project, repo).then(setBranches, () => setBranches([]))
  const choose = (one: Branch) => {
    if (one.root !== null) tabs.chooseCheckout(one.root)
    else void openBranch(project, repo, one.name).then(tabs.chooseCheckout, () => {})
  }

  const sections = menuOf(
    section(
      ...branches.map((one) => ({
        id: one.root ?? `branch ${one.name}`,
        label: one.name,
        icon: 'branch' as const,
        selected: one.root === checkout,
        onSelect: () => one.root !== checkout && choose(one),
      })),
    ),
    section({ id: 'new-branch', label: 'New Branch', icon: 'plus', onSelect: () => setNaming(true) }),
  )

  return (
    <>
      <Menu label={`Branch ${name}`} sections={sections} align="end" anchorClass={SELECT_ANCHOR} onOpen={read}>
        <Icon name="branch" size={12} className="shrink-0" />
        <span className="truncate">{name}</span>
        <Icon name="chevrons-up-down" size={12} className="shrink-0 opacity-75" />
      </Menu>
      {naming && (
        <NewBranchDialog
          onSubmit={async (wanted) => tabs.chooseCheckout(await createBranch(project, repo, wanted))}
          onClose={() => setNaming(false)}
        />
      )}
    </>
  )
}
