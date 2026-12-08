'use client'

import { useEffect } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import type { DocChange, DocRef } from '@/types/Doc'
import type { ProjectChange } from '@/types/Project'
import type { OpenTabs, Tab } from '@/types/Tab'
import {
  NO_TABS,
  docTabsRemoved,
  parseStoredTabs,
  withDocOpened,
  withDocsMoved,
  withScopeRemoved,
  withScopeRenamed,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
} from '@/utils/Tabs'

const TABS_KEY = 'brood.tabs'

export function useTabsState(
  scope: string | null,
  projectChange: ProjectChange | null,
  docChange: DocChange | null,
  onTabsClosed: (closed: Tab[]) => void,
) {
  const [openTabs, setOpenTabs] = usePersistedState<OpenTabs>(TABS_KEY, NO_TABS, parseStoredTabs)

  useEffect(() => {
    if (projectChange?.kind === 'renamed') setOpenTabs((current) => withScopeRenamed(current, projectChange.from, projectChange.to))
    if (projectChange?.kind === 'removed') {
      onTabsClosed(projectChange.names.flatMap((name) => openTabs.tabsByScope[name] ?? []))
      setOpenTabs((current) => projectChange.names.reduce(withScopeRemoved, current))
    }
  }, [projectChange])

  useEffect(() => {
    if (docChange === null) return
    const { project } = docChange
    if (docChange.kind === 'moved') return setOpenTabs((current) => withDocsMoved(current, project, docChange))
    const closing = docTabsRemoved(openTabs.tabsByScope[project] ?? [], docChange)
    onTabsClosed(closing)
    setOpenTabs((current) =>
      withTabsClosed(
        current,
        project,
        closing.map((tab) => tab.id),
      ),
    )
  }, [docChange])

  const tabs = scope === null ? [] : (openTabs.tabsByScope[scope] ?? [])

  return {
    scope,
    tabsByScope: openTabs.tabsByScope,
    tabs,
    activeId: scope === null ? null : (openTabs.activeByScope[scope] ?? null),
    open(tab: Tab | ((current: OpenTabs) => Tab)) {
      if (scope === null) return
      setOpenTabs((current) => withTabOpened(current, scope, typeof tab === 'function' ? tab(current) : tab))
    },
    openDoc(ref: DocRef) {
      if (scope !== null) setOpenTabs((current) => withDocOpened(current, scope, ref))
    },
    pick(id: string) {
      if (scope !== null) setOpenTabs((current) => withTabPicked(current, scope, id))
    },
    close(closing: Tab[]) {
      if (scope === null) return
      const closingIds = closing.map((tab) => tab.id)
      setOpenTabs((current) => withTabsClosed(current, scope, closingIds))
      onTabsClosed(closing)
    },
    dropped(tabScope: string, id: string) {
      setOpenTabs((current) => withTabsClosed(current, tabScope, [id]))
    },
  }
}
