'use client'

import { IconButton } from '@/components/core/surface/IconButton'
import { PANEL } from '@/components/core/surface/Panel'
import { useInbox } from '@/hooks/inbox/useInbox'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { cx } from '@/utils/core/Cx'

// The open project's inbox, in the corner of the top bar: marked while any of its automations' agents wait on the person, and opened in a tab.
export function InboxButton() {
  const workspace = useWorkspace()
  if (!workspace.active) return null
  return <ProjectInboxButton key={workspace.active.name} project={workspace.active.name} />
}

function ProjectInboxButton({ project }: { project: string }) {
  const tabs = useTabs()
  const inbox = useInbox(project)
  const waiting = inbox.items.length
  const label = waiting === 0 ? 'Inbox' : `Inbox, ${waiting} waiting`

  return (
    <div className={cx(PANEL, 'relative shrink-0')}>
      <IconButton
        icon="inbox"
        iconSize={14}
        label={label}
        title={label}
        pressed={tabs.activeTab?.kind === 'inbox'}
        className="size-row aria-pressed:bg-ink/6 aria-pressed:text-ink"
        onClick={tabs.openInbox}
      />
      {waiting > 0 && <span className="pointer-events-none absolute top-1 right-1 size-1.5 rounded-full bg-danger" aria-hidden />}
    </div>
  )
}
