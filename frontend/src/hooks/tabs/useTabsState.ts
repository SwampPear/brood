'use client'

import { useEffect, useRef, useState } from 'react'
import type { OpenTabs, Tab } from '@/types/Tab'
import { NO_TABS, parseStoredTabs, withTabOpened, withTabPicked, withTabsClosed } from '@/utils/Tabs'

const TABS_KEY = 'brood.tabs'

export function useTabsState(scope: string | null, onTabsClosed: (closed: Tab[]) => void) {
  const [openTabs, setOpenTabs] = useState<OpenTabs>(NO_TABS)
  // The first render has no localStorage to read, and writing before reading would empty what is about to be restored.
  const hydrated = useRef(false)

  useEffect(() => {
    setOpenTabs(parseStoredTabs(localStorage.getItem(TABS_KEY)))
    hydrated.current = true
  }, [])

  useEffect(() => {
    if (hydrated.current) localStorage.setItem(TABS_KEY, JSON.stringify(openTabs))
  }, [openTabs])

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
