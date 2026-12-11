'use client'

import { Icon } from '@/components/core/icon/Icon'
import { ROW } from '@/components/core/surface/Row'
import { useInbox } from '@/hooks/inbox/useInbox'
import { useTabs } from '@/hooks/tabs/useTabs'
import { cx } from '@/utils/core/Cx'

// The project's inbox, shown above its agents: how many of its automations' agents wait on the person, opened in a tab.
export function InboxRow({ project }: { project: string }) {
  const tabs = useTabs()
  const inbox = useInbox(project)
  const shown = tabs.tabs.find((tab) => tab.id === tabs.activeId)?.kind === 'inbox'
  const waiting = inbox.items.length

  return (
    <nav className="flex flex-col text-sm select-none" aria-label="Inbox">
      <div
        className={cx(ROW, 'aria-selected:bg-ink/10 aria-selected:text-ink')}
        role="button"
        aria-label={waiting === 0 ? 'Inbox' : `Inbox, ${waiting} waiting`}
        aria-selected={shown}
        tabIndex={0}
        onClick={tabs.openInbox}
        onKeyDown={(event) => event.key === 'Enter' && tabs.openInbox()}
      >
        <Icon name="inbox" size={14} className="shrink-0" />
        <span className="min-w-0 truncate">Inbox</span>
        {waiting > 0 && (
          <span className="ml-auto rounded-full bg-danger/15 px-[0.4rem] text-xs text-danger" aria-hidden>
            {waiting}
          </span>
        )}
      </div>
    </nav>
  )
}
