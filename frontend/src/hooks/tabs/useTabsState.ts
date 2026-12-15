'use client'

import { useEffect } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { useProjects } from '@/hooks/explorer/useProjects'
import { useTree } from '@/hooks/explorer/useTree'
import type { PaneLayout, Tab, TabSide } from '@/types/Tab'
import type { TerminalAgentId } from '@/types/Terminal'
import {
  NO_TABS,
  docTab,
  parseStoredTabs,
  inboxTab,
  projectSettingsTab,
  settingsTab,
  terminalRootOf,
  terminalTab,
  watchingTab,
  withFileMoved,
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

  const tabs = project === null ? [] : (openTabs.tabsByProject[project] ?? [])
  const activeId = project === null ? null : (openTabs.activeByProject[project] ?? null)

  const open = (tab: Tab) => {
    if (project !== null) setOpenTabs((current) => withTabOpened(current, project, tab))
  }

  return {
    project,
    tabs,
    activeId,
    activeTab: tabs.find((tab) => tab.id === activeId) ?? null,
    openFile: (root: string, path: string) => open(docTab(root, path)),
    openTerminal: (agent?: TerminalAgentId) => open(terminalTab(newSession(), terminalRootOf(tree.roots), agent)),
    // A shell that has a tab already is shown in that one.
    watchShell: (session: string, name: string) => open(watchingTab(session, name)),
    openSettings: () => open(settingsTab()),
    openInbox: () => open(inboxTab()),
    openProjectSettings: () => open(projectSettingsTab()),
    // The project at `from` was renamed to `to`, or deleted when `to` is null.
    projectMoved(from: string, to: string | null) {
      setOpenTabs((current) => withProjectMoved(current, from, to))
    },
    fileMoved(root: string, from: string, to: string) {
      if (project !== null) setOpenTabs((current) => withFileMoved(current, project, root, from, to))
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
