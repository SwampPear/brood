'use client'

import { ICON_BUTTON } from '@/components/core/IconButton'
import { Icon } from '@/components/icon/Icon'
import { useTabs } from '@/hooks/tabs/useTabs'

// The open project's inbox, in the corner of the top bar, opened in a tab. It will be marked while any agent waits on the person; none does yet.
export function InboxButton() {
  const tabs = useTabs()
  if (tabs.project === null) return null
  return (
    <div className="relative shrink-0 rounded-sm bg-surface-raised">
      <button
        type="button"
        className={`${ICON_BUTTON} size-row aria-pressed:bg-fg/6 aria-pressed:text-fg`}
        aria-label="Inbox"
        title="Inbox"
        aria-pressed={tabs.activeTab?.kind === 'inbox'}
        onClick={tabs.openInbox}
      >
        <Icon name="inbox" size={14} />
      </button>
    </div>
  )
}
