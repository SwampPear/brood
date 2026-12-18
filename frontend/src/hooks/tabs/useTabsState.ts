'use client'

import { useEffect } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { useProjects } from '@/hooks/explorer/useProjects'
import { useTree } from '@/hooks/explorer/useTree'
import type { PaneLayout, Tab, TabSide } from '@/types/Tab'
import type { TerminalAgentId } from '@/types/Terminal'
import { PROJECT_ROOT } from '@/types/Tree'
import {
  NO_TABS,
  docTab,
  parseStoredTabs,
  automationsTab,
  inboxTab,
  projectSettingsTab,
  settingsTab,
  tabsOnShow,
  terminalTab,
  watchingTab,
  withCheckoutChosen,
  withCheckoutDeleted,
  withFileMoved,
  withFolderDeleted,
  withTabMoved,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
  withProjectMoved,
  withTabsPruned,
  withTerminalLaidOut,
} from '@/utils/tabs/Tabs'
import { layoutOf, sessionsOf } from '@/utils/terminal/PaneLayout'
import { endShell, newSession } from '@/utils/terminal/Shells'

const TABS_KEY = 'brood.tabs'

// The open project's tabs, kept in the page. A tab whose file the tree has lost is closed by comparing, so a delete, a rename and a move are all one case.
export function useTabsState() {
  const { open: project } = useProjects()
  const tree = useTree()
  const [openTabs, setOpenTabs, hydrated] = usePersistedState(TABS_KEY, NO_TABS, parseStoredTabs)

  // Only a tree read of this project, and a read that worked: after a switch the roots are still the last project's, and after a lost connection there are none.
  useEffect(() => {
    if (!hydrated || project === null || tree.project !== project || tree.error !== null) return
    setOpenTabs((current) => withTabsPruned(current, project, tree.roots))
  }, [hydrated, project, tree.project, tree.roots, tree.error, setOpenTabs])

  const roots = tree.project === project ? tree.roots : []
  const shown = project === null ? { checkout: null, tabs: [], activeId: null } : tabsOnShow(openTabs, project, roots)
  const { tabs, activeId } = shown
  const checkout = shown.checkout ?? (project !== null && tree.error !== null ? PROJECT_ROOT : null)

  const open = (tab: Tab) => {
    if (project !== null) setOpenTabs((current) => withTabOpened(current, project, tab))
  }

  return {
    project,
    checkout, // Null until the project's roots are read.
    branch: roots.find((one) => one.root === checkout)?.branch ?? null,
    tabs, // The checkout's and the project's.
    allTabs: project === null ? [] : (openTabs.tabsByProject[project] ?? []),
    activeId,
    activeTab: tabs.find((tab) => tab.id === activeId) ?? null,
    openFile: (root: string, path: string) => open(docTab(root, path)),
    openTerminal: (agent?: TerminalAgentId) => open(terminalTab(newSession(), checkout ?? PROJECT_ROOT, agent)),
    // A shell that has a tab already is shown in that one.
    watchShell: (session: string, name: string) => open(watchingTab(session, name)),
    openSettings: () => open(settingsTab()),
    openInbox: () => open(inboxTab()),
    openAutomations: () => open(automationsTab()),
    openProjectSettings: () => open(projectSettingsTab()),
    chooseCheckout(root: string) {
      if (project !== null) setOpenTabs((current) => withCheckoutChosen(current, project, root))
    },
    checkoutDeleted(root: string) {
      if (project !== null) setOpenTabs((current) => withCheckoutDeleted(current, project, root))
    },
    // The project at `from` was renamed to `to`, or deleted when `to` is null.
    projectMoved(from: string, to: string | null) {
      setOpenTabs((current) => withProjectMoved(current, from, to))
    },
    fileMoved(root: string, from: string, to: string) {
      if (project !== null) setOpenTabs((current) => withFileMoved(current, project, root, from, to))
    },
    folderDeleted(root: string, folder: string) {
      if (project !== null) setOpenTabs((current) => withFolderDeleted(current, project, root, folder))
    },
    layOutTerminal(id: string, change: (layout: PaneLayout) => PaneLayout | null) {
      if (project !== null) setOpenTabs((current) => withTerminalLaidOut(current, project, id, change))
    },
    pick(id: string) {
      if (project !== null) setOpenTabs((current) => withTabPicked(current, project, id))
    },
    move(id: string, besideId: string, side: TabSide) {
      if (project !== null) setOpenTabs((current) => withTabMoved(current, project, id, besideId, side))
    },
    // A terminal's shell ends with its tab, unless the tab was only watching it.
    close(closing: Tab[]) {
      for (const tab of closing)
        if (tab.kind === 'terminal' && tab.watching === undefined) for (const session of sessionsOf(layoutOf(tab))) endShell(session)
      if (project !== null)
        setOpenTabs((current) =>
          withTabsClosed(
            current,
            project,
            closing.map((tab) => tab.id),
          ),
        )
    },
  }
}
