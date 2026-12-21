'use client'

import { ICON_BUTTON } from '@/components/core/IconButton'
import { Icon } from '@/components/icon/Icon'
import { useInbox } from '@/hooks/inbox/useInbox'
import { useTabs } from '@/hooks/tabs/useTabs'

// The open project's inbox, in the corner of the top bar, opened in a tab and marked while anything in it waits on the person.
export function InboxButton() {
  const { project } = useTabs()
  return project === null ? null : <ProjectInboxButton key={project} project={project} />
}

function ProjectInboxButton({ project }: { project: string }) {
  const tabs = useTabs()
  const { inbox } = useInbox(project)
  const waiting = inbox === null ? 0 : inbox.questions.length + inbox.stuck.length
  const label = waiting === 0 ? 'Inbox' : `Inbox, ${waiting} waiting`
  return (
    <div className="relative shrink-0 rounded-sm bg-surface-raised">
      <button
        type="button"
        className={`${ICON_BUTTON} size-row aria-pressed:bg-fg/6 aria-pressed:text-fg`}
        aria-label={label}
        title={label}
        aria-pressed={tabs.activeTab?.kind === 'inbox'}
        onClick={tabs.openInbox}
      >
        <Icon name="inbox" size={14} />
      </button>
      {waiting > 0 && <span className="pointer-events-none absolute top-1 right-1 size-1.5 rounded-full bg-danger" aria-hidden />}
    </div>
  )
}
