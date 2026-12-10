'use client'

import { useRouter } from 'next/navigation'
import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import { Menu, type MenuSection, type MenuAction } from '@/components/core/menu/Menu'
import { Icon } from '@/components/core/icon/Icon'
import { ICON_BUTTON, ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useUnsettledDisputes } from '@/hooks/tabs/useUnsettledDisputes'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { isRepoRoot, type DocRoot, type TreeRoot } from '@/types/Doc'
import type { Tab } from '@/types/Tab'
import { cx } from '@/utils/Cx'
import { motherTabOf, newTerminalTab } from '@/utils/Tabs'
import { stateOf } from '@/utils/TerminalStates'
import { BranchMenu } from '../explorer/BranchMenu'
import { agentLookOf } from '../terminal/AgentLooks'
import { StatusDot } from '../terminal/StatusDot'
import { tabKindOf } from './TabKinds'

const TAB =
  'group flex h-row min-w-0 max-w-44 cursor-default items-center gap-[0.35rem] rounded-sm pr-[0.15rem] pl-[0.4rem] text-xs font-semibold text-ink/60 hover:bg-ink/6 hover:text-ink aria-selected:bg-raised aria-selected:text-ink'

// The checkout whose branch the strip offers: the one chosen, else the project's first.
function branchRootOf(roots: TreeRoot[], chosen: DocRoot): TreeRoot | undefined {
  const repos = roots.filter((tree) => tree.branch !== undefined)
  return repos.find((tree) => tree.root === chosen) ?? repos[0]
}

export function TabStrip() {
  const tabs = useTabs()
  const workspace = useWorkspace()
  const router = useRouter()
  const [unlocking, setUnlocking] = useState(false)
  const motherTab = motherTabOf(tabs.tabs)
  const unsettled = useUnsettledDisputes(motherTab !== undefined, workspace.roots)
  if (tabs.scope === null) return <div className="flex-1" />

  const branchRoot = branchRootOf(workspace.roots, tabs.root)
  // A terminal belongs to a checkout: the one chosen, else the one whose branch the strip offers. Only a project with no repository has nowhere but its own folder.
  const terminalRoot = isRepoRoot(tabs.root) ? tabs.root : branchRoot?.root
  const openTerminal = (agent?: string) => tabs.open((current) => newTerminalTab(current, agent, terminalRoot))
  const mother = workspace.profile?.mother ?? null
  // Mother serves the whole project, so its tab opens in the project's folder wherever the active tab is.
  const openMotherTab = (agent: string) => tabs.open((current) => ({ ...newTerminalTab(current, agent), mother: true }))
  // A project has one mother: choosing it again goes to the tab it has. A locked mother has no shell behind its tab, since the server lost the passphrase when it stopped, so unlocking opens it afresh.
  const openMother = () => {
    if (!mother) return router.push('/settings?section=mother')
    if (!mother.unlocked) return setUnlocking(true)
    if (motherTab) return tabs.pick(motherTab.id)
    openMotherTab(mother.agent)
  }
  const newTabMenu: MenuSection[] = [
    {
      actions: [
        { id: 'terminal', label: 'Terminal', icon: 'terminal', onSelect: () => openTerminal() },
        ...workspace.agents.map(({ id }): MenuAction => ({ id, ...agentLookOf(id), onSelect: () => openTerminal(id) })),
      ],
    },
    { actions: [{ id: 'mother', label: 'Mother', icon: 'crown', onSelect: openMother }] },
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
    <div className="flex min-w-0 flex-1 items-center gap-gutter">
      <div className="flex min-w-0 items-center gap-gutter overflow-x-auto" role="tablist" aria-label="Open tabs">
        {tabs.shown.map((tab, index) => {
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
                {tab === motherTab && unsettled > 0 && (
                  <span
                    className="shrink-0 rounded-full bg-opal-violet/20 px-[0.3rem] text-[0.65rem] leading-[1.1rem] text-ink"
                    aria-label={`${unsettled} unsettled ${unsettled === 1 ? 'dispute' : 'disputes'}`}
                  >
                    {unsettled}
                  </span>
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
      {unlocking && mother && (
        <NamePrompt
          title="Unlock Mother"
          confirmLabel="Unlock"
          description="Brood keeps only a hash of mother's passphrase, so it asks for the passphrase again after it restarts."
          fieldLabel="Passphrase"
          placeholder="Mother's passphrase"
          mono
          onSubmit={async (passphrase) => {
            const refusal = await workspace.unlockMother(passphrase)
            if (refusal !== null) return refusal
            // Opened before the dead tab closes, so the new one is numbered past it and connects afresh rather than taking over its pane.
            openMotherTab(mother.agent)
            if (motherTab) tabs.close([motherTab])
            return null
          }}
          onClose={() => setUnlocking(false)}
        />
      )}
      {branchRoot && (
        <div className="ml-auto flex min-w-0 shrink">
          <BranchMenu root={branchRoot.root} branch={branchRoot.branch ?? ''} />
        </div>
      )}
    </div>
  )
}
