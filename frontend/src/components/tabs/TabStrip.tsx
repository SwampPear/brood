'use client'

import { ContextMenu } from '@/components/core/menu/ContextMenu'
import type { MenuSection, MenuAction } from '@/components/core/menu/Menu'
import { Icon } from '@/components/core/icon/Icon'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { Tab } from '@/types/Tab'
import { cx } from '@/utils/Cx'
import { nextTerminalId } from '@/utils/Tabs'
import { tabKindOf } from './TabKinds'

const TAB =
  'group flex h-row min-w-0 max-w-44 cursor-default items-center gap-[0.35rem] rounded-sm pr-[0.15rem] pl-[0.4rem] text-xs font-semibold text-ink/60 hover:bg-ink/6 hover:text-ink aria-selected:bg-raised aria-selected:text-ink'

export function TabStrip() {
  const tabs = useTabs()
  if (tabs.scope === null) return <div className="flex-1" />

  const menuFor = (tab: Tab, index: number): MenuSection<MenuAction>[] => {
    const others = tabs.tabs.filter((other) => other.id !== tab.id)
    const rightward = tabs.tabs.slice(index + 1)
    return [
      { actions: [{ id: 'close', label: 'Close', icon: 'close', onSelect: () => tabs.close([tab]) }] },
      {
        actions: [
          { id: 'close-right', label: 'Close to the right', closing: rightward },
          { id: 'close-others', label: 'Close others', closing: others },
        ]
          .filter(({ closing }) => closing.length > 0)
          .map(({ id, label, closing }): MenuAction => ({ id, label, onSelect: () => tabs.close(closing) }))
          .concat({ id: 'close-all', label: 'Close all', danger: true, onSelect: () => tabs.close(tabs.tabs) }),
      },
    ]
  }

  return (
    <div className="flex min-w-0 flex-1 items-center gap-gutter">
      <button
        type="button"
        className={cx(ICON_BUTTON, 'ml-0 size-row')}
        aria-label="New terminal"
        title="New terminal"
        onClick={() => tabs.open((current) => ({ kind: 'terminal', id: nextTerminalId(current) }))}
      >
        <Icon name="plus" size={14} />
      </button>
      <div className="flex min-w-0 flex-1 items-center gap-gutter overflow-x-auto" role="tablist" aria-label="Open tabs">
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
                onClick={() => tabs.pick(tab.id)}
                onKeyDown={(event) => event.key === 'Enter' && tabs.pick(tab.id)}
                onAuxClick={(event) => event.button === 1 && tabs.close([tab])}
              >
                <Icon name={kind.icon} size={12} className="shrink-0" />
                <span className="min-w-0 truncate">{label}</span>
                <button
                  type="button"
                  className={cx(ICON_BUTTON, 'ml-1 size-4 opacity-0 group-hover:opacity-100 group-aria-selected:opacity-100')}
                  aria-label={`Close ${label}`}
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
