'use client'

import { Icon } from '@/components/core/icon/Icon'
import { SELECTABLE_ROW } from '@/components/core/surface/Row'
import { useInbox } from '@/hooks/inbox/useInbox'
import { useTabs } from '@/hooks/tabs/useTabs'

// The project's inbox, shown above its agents: how many of its automations' agents wait on the person, opened in a tab.
export function InboxRow({ project }: { project: string }) {
  const tabs = useTabs()
  const inbox = useInbox(project)
  const shown = tabs.activeTab?.kind === 'inbox'
  const waiting = inbox.items.length

  return (
    <nav className="flex flex-col text-sm select-none" aria-label="Inbox">
      <div
        className={SELECTABLE_ROW}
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
