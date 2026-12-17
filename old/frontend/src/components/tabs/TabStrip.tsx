'use client'

import { ContextMenu } from '@/components/core/menu/ContextMenu'
import { Menu, type MenuSection, type MenuAction } from '@/components/core/menu/Menu'
import { Icon, isIconName } from '@/components/core/icon/Icon'
import { ICON_BUTTON_ANCHOR, IconButton } from '@/components/core/surface/IconButton'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useTabDrag } from '@/hooks/tabs/useTabDrag'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Tab } from '@/types/Tab'
import { cx } from '@/utils/core/Cx'
import { branchRootOf, newTerminalTab, terminalRootOf } from '@/utils/tabs/Tabs'
import { layoutOf, sessionsOf } from '@/utils/terminal/PaneLayout'
import { mostUrgentOf } from '@/utils/terminal/TerminalStates'
import { BranchMenu } from '@/components/explorer/BranchMenu'
import { terminalAgentLookOf } from '@/components/terminal/TerminalAgentLooks'
import { StatusDot } from '@/components/terminal/StatusDot'
import { tabKindOf } from '@/components/tabs/TabKinds'

const TAB =
  'group flex h-row min-w-0 max-w-44 cursor-default items-center gap-[0.35rem] rounded-sm pr-[0.15rem] pl-[0.4rem] text-xs font-semibold text-ink/60 hover:bg-ink/6 hover:text-ink aria-selected:bg-raised aria-selected:text-ink data-dragging:opacity-45 data-[drop=before]:shadow-[inset_2px_0_var(--color-accent)] data-[drop=after]:shadow-[inset_-2px_0_var(--color-accent)]'

export function TabStrip() {
  const tabs = useTabs()
  const drag = useTabDrag(
    tabs.shown.map((tab) => tab.id),
    tabs.move,
  )
  const workspace = useWorkspace()
  const listed = useExtensions(tabs.scope)
  if (tabs.scope === null) return <div className="flex-1" />

  const branchRoot = branchRootOf(workspace.roots, tabs.root)
  const terminalRoot = terminalRootOf(workspace.roots, tabs.root)
  const openTerminal = (terminalAgent?: string) => tabs.open((current) => newTerminalTab(current, terminalAgent, terminalRoot))
  const views = listed.extensions
    .filter((extension) => extension.error === undefined)
    .flatMap((extension) => extension.views.map((view) => ({ extension, view })))
  const extensionActions = views.map(
    ({ extension, view }): MenuAction => ({
      id: `extension:${extension.source}:${extension.name}:${view.id}`,
      label: views.filter((other) => other.view.title === view.title).length > 1 ? `${view.title} · ${extension.title}` : view.title,
      icon: isIconName(view.icon) ? view.icon : 'file',
      onSelect: () => tabs.openExtension(extension, view),
    }),
  )
  const newTabMenu: MenuSection[] = [
    {
      actions: [
        { id: 'terminal', label: 'Terminal', icon: 'terminal', onSelect: () => openTerminal() },
        ...workspace.terminalAgents.map(({ id }): MenuAction => ({ id, ...terminalAgentLookOf(id), onSelect: () => openTerminal(id) })),
      ],
    },
    ...(extensionActions.length > 0 ? [{ actions: extensionActions }] : []),
  ]

  const menuFor = (tab: Tab, index: number): MenuSection<MenuAction>[] => {
    const others = tabs.shown.filter((other) => other.id !== tab.id)
    const rightward = tabs.shown.slice(index + 1)
    return [
      { actions: [{ id: 'close', label: 'Close', icon: 'close', onSelect: () => tabs.close([tab]) }] },
      {
        actions: [
          { id: 'close-right', label: 'Close to the Right', closing: rightward },
          { id: 'close-others', label: 'Close Others', closing: others },
        ]
          .filter(({ closing }) => closing.length > 0)
          .map(({ id, label, closing }): MenuAction => ({ id, label, icon: 'close', onSelect: () => tabs.close(closing) }))
          .concat({ id: 'close-all', label: 'Close All', icon: 'close', danger: true, onSelect: () => tabs.close(tabs.shown) }),
      },
    ]
  }

  return (
    <div className="flex min-w-0 flex-1 items-center gap-gutter" onDragOver={drag.overStrip} onDragLeave={drag.leaveStrip} onDrop={drag.drop}>
      <div className="flex min-w-0 items-center gap-gutter overflow-x-auto" role="tablist" aria-label="Open tabs" onDragOver={drag.overTabs}>
        {tabs.shown.map((tab, index) => {
          const kind = tabKindOf(tab)
          const label = kind.label(tab)
          const state = tab.kind === 'terminal' ? mostUrgentOf(workspace.terminalStates, sessionsOf(layoutOf(tab))) : null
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
                {state && <StatusDot state={state} label={state} />}
                <IconButton
                  icon="close"
                  iconSize={10}
                  label={`Close ${label}`}
                  className="ml-auto size-4 opacity-0 group-hover:opacity-100 group-aria-selected:opacity-100"
                  onClick={(event) => {
                    event.stopPropagation()
                    tabs.close([tab])
                  }}
                />
              </div>
            </ContextMenu>
          )
        })}
      </div>
      <Menu hover label="New tab" anchorLabel="New tab" anchorClass={cx(ICON_BUTTON_ANCHOR, 'size-row')} sections={newTabMenu}>
        <Icon name="plus" size={14} />
      </Menu>
      {branchRoot && (
        <div className="ml-auto flex min-w-0 shrink">
          <BranchMenu root={branchRoot.root} branch={branchRoot.branch ?? ''} />
        </div>
      )}
    </div>
  )
}
