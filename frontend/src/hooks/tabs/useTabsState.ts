'use client'

import { useEffect } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { useProjects } from '@/hooks/explorer/useProjects'
import { useTree } from '@/hooks/explorer/useTree'
import type { Tab } from '@/types/Tab'
import type { TabSide } from '@/types/Tab'
import {
  NO_TABS,
  docTab,
  parseStoredTabs,
  inboxTab,
  projectSettingsTab,
  settingsTab,
  withTabMoved,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
  withProjectMoved,
  withTabsPruned,
} from '@/utils/tabs/Tabs'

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

  return {
    project,
    tabs,
    activeId,
    activeTab: tabs.find((tab) => tab.id === activeId) ?? null,
    openFile(root: string, path: string) {
      if (project !== null) setOpenTabs((current) => withTabOpened(current, project, docTab(root, path)))
    },
    openSettings() {
      if (project !== null) setOpenTabs((current) => withTabOpened(current, project, settingsTab()))
    },
    openInbox() {
      if (project !== null) setOpenTabs((current) => withTabOpened(current, project, inboxTab()))
    },
    openProjectSettings() {
      if (project !== null) setOpenTabs((current) => withTabOpened(current, project, projectSettingsTab()))
    },
    // The project at `from` was renamed to `to`, or deleted when `to` is null.
    projectMoved(from: string, to: string | null) {
      setOpenTabs((current) => withProjectMoved(current, from, to))
    },
    pick(id: string) {
      if (project !== null) setOpenTabs((current) => withTabPicked(current, project, id))
    },
    move(id: string, besideId: string, side: TabSide) {
      if (project !== null) setOpenTabs((current) => withTabMoved(current, project, id, besideId, side))
    },
    close(closing: Tab[]) {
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
