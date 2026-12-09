'use client'

import { ContextMenu } from '@/components/core/menu/ContextMenu'
import { Menu, type MenuSection, type MenuAction } from '@/components/core/menu/Menu'
import { Icon } from '@/components/core/icon/Icon'
import { ICON_BUTTON, ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRoot, TreeRoot } from '@/types/Doc'
import type { Tab } from '@/types/Tab'
import { cx } from '@/utils/Cx'
import { newTerminalTab } from '@/utils/Tabs'
import { stateOf } from '@/utils/TerminalStates'
import { BranchMenu } from '../explorer/BranchMenu'
import { agentLookOf } from '../terminal/AgentLooks'
import { StatusDot } from '../terminal/StatusDot'
import { tabKindOf } from './TabKinds'

const TAB =
  'group flex h-row min-w-0 max-w-44 cursor-default items-center gap-[0.35rem] rounded-sm pr-[0.15rem] pl-[0.4rem] text-xs font-semibold text-ink/60 hover:bg-ink/6 hover:text-ink aria-selected:bg-raised aria-selected:text-ink'

// The repo whose branch the strip offers: the active tab's, else the project's first.
function branchRootOf(roots: TreeRoot[], activeRoot: DocRoot | undefined): TreeRoot | undefined {
  const repos = roots.filter((tree) => tree.branch !== undefined)
  return repos.find((tree) => tree.root === activeRoot) ?? repos[0]
}

export function TabStrip() {
  const tabs = useTabs()
  const workspace = useWorkspace()
  if (tabs.scope === null) return <div className="flex-1" />

  // A new terminal opens where the active tab is, and the branch offered is that root's.
  const activeRoot = tabs.tabs.find((tab) => tab.id === tabs.activeId)?.root
  const branchRoot = branchRootOf(workspace.roots, activeRoot)
  const openTerminal = (agent?: string) => tabs.open((current) => newTerminalTab(current, agent, activeRoot))
  const newTabMenu: MenuSection[] = [
    {
      actions: [
        { id: 'terminal', label: 'Terminal', icon: 'terminal', onSelect: () => openTerminal() },
        ...workspace.agents.map(({ id }): MenuAction => ({ id, ...agentLookOf(id), onSelect: () => openTerminal(id) })),
      ],
    },
  ]

  const menuFor = (tab: Tab, index: number): MenuSection<MenuAction>[] => {
    const others = tabs.tabs.filter((other) => other.id !== tab.id)
    const rightward = tabs.tabs.slice(index + 1)
    return [
      { actions: [{ id: 'close', label: 'Close', icon: 'close', onSelect: () => tabs.close([tab]) }] },
      {
        actions: [
          { id: 'close-right', label: 'Close to the Right', closing: rightward },
          { id: 'close-others', label: 'Close Others', closing: others },
        ]
          .filter(({ closing }) => closing.length > 0)
          .map(({ id, label, closing }): MenuAction => ({ id, label, icon: 'close', onSelect: () => tabs.close(closing) }))
          .concat({ id: 'close-all', label: 'Close All', icon: 'close', danger: true, onSelect: () => tabs.close(tabs.tabs) }),
      },
    ]
  }

  return (
    <div className="flex min-w-0 flex-1 items-center gap-gutter">
      <div className="flex min-w-0 items-center gap-gutter overflow-x-auto" role="tablist" aria-label="Open tabs">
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
                <Icon name={kind.icon(tab)} size={12} className="shrink-0" />
                <span className="min-w-0 truncate">{label}</span>
                {tab.kind === 'terminal' && (
                  <StatusDot state={stateOf(workspace.terminalStates, tab.id)} label={stateOf(workspace.terminalStates, tab.id)} />
                )}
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
      <Menu hover label="New tab" anchorLabel="New tab" anchorClass={cx(ICON_BUTTON_ANCHOR, 'ml-0! size-row')} sections={newTabMenu}>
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
