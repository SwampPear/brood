'use client'

import { ContextMenu } from '@/components/core/ContextMenu'
import { Icon } from '@/components/icon/Icon'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { useTabDrag } from '@/hooks/tabs/useTabDrag'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { Tab } from '@/types/Tab'
import type { MenuSection } from '@/types/Menu'
import { tabKindOf } from './TabKinds'

const TAB =
  'group flex h-row min-w-0 max-w-44 cursor-default items-center gap-[0.35rem] rounded-sm pr-[0.15rem] pl-[0.4rem] text-xs font-semibold text-fg/60 hover:bg-fg/6 hover:text-fg aria-selected:bg-surface-raised aria-selected:text-fg data-dragging:opacity-45 data-[drop=before]:shadow-[inset_2px_0_var(--color-accent)] data-[drop=after]:shadow-[inset_-2px_0_var(--color-accent)]'

export function TabStrip() {
  const tabs = useTabs()
  const drag = useTabDrag(
    tabs.tabs.map((tab) => tab.id),
    tabs.move,
  )

  // Close to the Right and Close Others are left out where there is nothing for them to close.
  const menuFor = (tab: Tab, index: number): MenuSection[] => {
    const closing = [
      { id: 'close-right', label: 'Close to the Right', tabs: tabs.tabs.slice(index + 1) },
      { id: 'close-others', label: 'Close Others', tabs: tabs.tabs.filter((other) => other.id !== tab.id) },
    ].filter((one) => one.tabs.length > 0)
    return [
      { actions: [{ id: 'close', label: 'Close', icon: 'close', onSelect: () => tabs.close([tab]) }] },
      {
        actions: [
          ...closing.map(({ id, label, tabs: closed }) => ({ id, label, icon: 'close' as const, onSelect: () => tabs.close(closed) })),
          { id: 'close-all', label: 'Close All', icon: 'close' as const, onSelect: () => tabs.close(tabs.tabs) },
        ],
      },
    ]
  }

  return (
    <div className="flex min-w-0 flex-1 items-center" onDragOver={drag.overStrip} onDragLeave={drag.leaveStrip} onDrop={drag.drop}>
      <div className="flex min-w-0 items-center gap-gutter overflow-x-auto" role="tablist" aria-label="Open tabs" onDragOver={drag.overTabs}>
        {tabs.tabs.map((tab, index) => {
          const kind = tabKindOf(tab)
          const label = kind.label(tab)
          return (
            <ContextMenu key={tab.id} label={label} sections={menuFor(tab, index)}>
              <div
                className={TAB}
                role="tab"
                tabIndex={0}
                aria-label={label}
                aria-selected={tab.id === tabs.activeId}
                data-dragging={tab.id === drag.dragging || undefined}
                data-drop={tab.id === drag.target?.id ? drag.target.side : undefined}
                draggable
                onDragStart={(event) => drag.start(event, tab.id)}
                onDragOver={(event) => drag.overTab(event, tab.id)}
                onDragEnd={drag.end}
                onClick={() => tabs.pick(tab.id)}
                onKeyDown={(event) => event.key === 'Enter' && tabs.pick(tab.id)}
                onAuxClick={(event) => event.button === 1 && tabs.close([tab])}
              >
                <Icon name={kind.icon(tab)} size={12} className="shrink-0" />
                <span className="min-w-0 truncate">{label}</span>
                <button
                  type="button"
                  aria-label={`Close ${label}`}
                  className={`${ICON_BUTTON} ml-auto size-4 opacity-0 group-hover:opacity-100 group-aria-selected:opacity-100`}
                  onClick={(event) => {
                    event.stopPropagation()
                    tabs.close([tab])
                  }}
                >
                  <Icon name="close" size={10} />
                </button>
              </div>
            </ContextMenu>
          )
        })}
      </div>
    </div>
  )
}
