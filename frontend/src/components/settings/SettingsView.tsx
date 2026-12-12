'use client'

import { useRouter } from 'next/navigation'
import { Fragment, type ReactNode } from 'react'
import { Failure } from '@/components/core/form/Failure'
import { Icon, type IconName } from '@/components/core/icon/Icon'
import { SELECTABLE_ROW } from '@/components/core/surface/Row'
import { useWorkspace, type Workspace } from '@/hooks/workspace/useWorkspace'
import { isRepoRoot, repoOf, worktreeBranchOf } from '@/utils/doc/Roots'
import { cx } from '@/utils/core/Cx'
import { repoSectionId, settingsUrlOf } from '@/utils/settings/Sections'
import { TerminalAgentsPanel } from './TerminalAgentsPanel'
import { ExtensionsPanel } from './ExtensionsPanel'
import { GeneralPanel } from './GeneralPanel'
import { ProjectPanel } from './ProjectPanel'
import { RepoPanel } from './RepoPanel'
import { WorktreesPanel } from './WorktreesPanel'

interface Section {
  id: string
  label: string
  icon: IconName
  // General is the profile's and follows you everywhere; Workflow is how the profile gets work done; Organization is the open project's and belongs to everyone in it.
  group: (typeof GROUPS)[number]
  shown: (workspace: Workspace) => boolean
  // Remounting a panel when this changes throws away a draft made for the profile or project that is no longer open.
  subject: (workspace: Workspace) => string
  panel: () => ReactNode
}

const GROUPS = ['General', 'Workflow', 'Organization'] as const

const SECTIONS: Section[] = [
  {
    id: 'general',
    label: 'Profile',
    icon: 'user',
    group: 'General',
    shown: (workspace) => workspace.profile !== null,
    subject: (workspace) => workspace.profile?.name ?? '',
    panel: () => <GeneralPanel />,
  },
  {
    id: 'agents',
    label: 'Terminal Agents',
    icon: 'bot',
    group: 'Workflow',
    shown: (workspace) => workspace.profile !== null,
    subject: (workspace) => workspace.profile?.name ?? '',
    panel: () => <TerminalAgentsPanel />,
  },
  {
    id: 'worktrees',
    label: 'Worktrees',
    icon: 'moon',
    group: 'Workflow',
    shown: (workspace) => workspace.profile !== null,
    subject: (workspace) => workspace.profile?.name ?? '',
    panel: () => <WorktreesPanel />,
  },
  {
    id: 'extensions',
    label: 'Extensions',
    icon: 'puzzle',
    group: 'Workflow',
    shown: (workspace) => workspace.profile !== null,
    subject: (workspace) => workspace.active?.name ?? '',
    panel: () => <ExtensionsPanel />,
  },
  {
    id: 'project',
    label: 'Project',
    icon: 'book',
    group: 'Organization',
    shown: (workspace) => workspace.active !== null,
    subject: (workspace) => workspace.active?.name ?? '',
    panel: () => <ProjectPanel />,
  },
]

// One section for each repo of the open project, under the project's.
const repoSections = (workspace: Workspace): Section[] =>
  workspace.roots
    .filter((tree) => isRepoRoot(tree.root) && worktreeBranchOf(tree.root) === undefined)
    .map((tree) => repoOf(tree.root))
    .map((name) => ({
      id: repoSectionId(name),
      label: name,
      icon: 'branch',
      group: 'Organization',
      shown: () => true,
      subject: (workspace) => `${workspace.active?.name}#${name}`,
      panel: () => <RepoPanel name={name} />,
    }))

// The content holds the middle of the pane and the list of sections hangs in the gutter to its left, so what is being edited sits where the eye is; once the gutter is too narrow for the list, the list takes a column of its own.
const PAGE =
  'grid min-h-0 flex-1 content-start items-start gap-x-8 gap-y-4 overflow-auto px-6 pt-12 pb-24 text-xs text-ink grid-cols-[minmax(0,1fr)_minmax(0,36rem)_minmax(0,1fr)] max-[64rem]:grid-cols-[11rem_minmax(0,1fr)]'

const RAIL = 'sticky top-0 col-start-1 row-start-1 flex w-44 flex-col gap-4 justify-self-end max-[64rem]:w-auto max-[64rem]:justify-self-stretch'

export function SettingsView({ section }: { section: string | null }) {
  const workspace = useWorkspace()
  const router = useRouter()
  const sections = [...SECTIONS, ...repoSections(workspace)].filter((candidate) => candidate.shown(workspace))
  // A section that went away, the project closed from the sidebar, falls back to the first rather than to nothing.
  const current = sections.find((candidate) => candidate.id === section) ?? sections[0]
  if (!current) return null

  return (
    <main className={PAGE}>
      <nav className={RAIL} aria-label="Settings">
        {GROUPS.map((group) => {
          const rows = sections.filter((candidate) => candidate.group === group)
          if (rows.length === 0) return null
          return (
            <div key={group} className="flex flex-col gap-inset">
              <h2 className="m-0 px-[0.4rem] pb-[0.15rem] text-[0.7rem] font-semibold text-ink-faint">{group}</h2>
              <div role="tablist" aria-label={`${group} settings`} className="flex flex-col gap-inset">
                {rows.map((row) => (
                  <button
                    key={row.id}
                    type="button"
                    role="tab"
                    aria-selected={row.id === current.id}
                    aria-controls="settings-panel"
                    onClick={() => router.replace(settingsUrlOf(row.id))}
                    className={cx(SELECTABLE_ROW, 'w-full text-left text-sm')}
                  >
                    <Icon name={row.icon} size={14} className="shrink-0" />
                    {row.label}
                  </button>
                ))}
              </div>
            </div>
          )
        })}
      </nav>

      <div id="settings-panel" role="tabpanel" aria-label={current.label} className="col-start-2 row-start-1 flex min-w-0 flex-col gap-5">
        <Failure message={workspace.failure} />
        <Fragment key={current.subject(workspace)}>{current.panel()}</Fragment>
      </div>
    </main>
  )
}
