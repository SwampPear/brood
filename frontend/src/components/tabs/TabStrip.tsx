'use client'

import { ContextMenu } from '@/components/core/ContextMenu'
import { Icon } from '@/components/icon/Icon'
import { StatusDot } from '@/components/terminal/StatusDot'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { useTabDrag } from '@/hooks/tabs/useTabDrag'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useTerminals } from '@/hooks/terminal/useTerminals'
import type { Tab } from '@/types/Tab'
import type { MenuSection } from '@/types/Menu'
import { menuOf, section } from '@/utils/core/Menus'
import { layoutOf, sessionsOf } from '@/utils/terminal/PaneLayout'
import { mostUrgentOf } from '@/utils/terminal/ShellStates'
import { NewTabMenu } from './NewTabMenu'
import { tabKindOf } from './TabKinds'

const TAB =
  'group flex h-row min-w-0 max-w-44 cursor-default items-center gap-tight rounded-sm pr-[0.15rem] pl-pad text-xs font-semibold text-fg/60 hover:bg-fg/6 hover:text-fg aria-selected:bg-surface-raised aria-selected:text-fg data-dragging:opacity-45 data-[drop=before]:shadow-[inset_2px_0_var(--color-accent)] data-[drop=after]:shadow-[inset_-2px_0_var(--color-accent)]'

export function TabStrip() {
  const tabs = useTabs()
  const terminals = useTerminals()
  const drag = useTabDrag(
    tabs.tabs.map((tab) => tab.id),
    tabs.move,
  )

  // Close to the Right and Close Others are left out where there is nothing for them to close.
  const menuFor = (tab: Tab, index: number): MenuSection[] => {
    const closeEntry = (id: string, label: string, closed: Tab[]) =>
      closed.length > 0 && { id, label, icon: 'close' as const, onSelect: () => tabs.close(closed) }
    return menuOf(
      section(closeEntry('close', 'Close', [tab])),
      section(
        closeEntry('close-right', 'Close to the Right', tabs.tabs.slice(index + 1)),
        closeEntry(
          'close-others',
          'Close Others',
          tabs.tabs.filter((other) => other.id !== tab.id),
        ),
        closeEntry('close-all', 'Close All', tabs.tabs),
      ),
    )
  }

  return (
    <div className="flex min-w-0 flex-1 items-center gap-gutter" onDragOver={drag.overStrip} onDragLeave={drag.leaveStrip} onDrop={drag.drop}>
      <div
        className="flex min-w-0 items-center gap-gutter overflow-x-auto empty:hidden"
        role="tablist"
        aria-label="Open tabs"
        onDragOver={drag.overTabs}
      >
        {tabs.tabs.map((tab, index) => {
          const kind = tabKindOf(tab)
          const label = kind.label(tab)
          const state = tab.kind === 'terminal' && mostUrgentOf(terminals, sessionsOf(layoutOf(tab)))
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
                {state && <StatusDot state={state} />}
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
      <NewTabMenu />
    </div>
  )
}
