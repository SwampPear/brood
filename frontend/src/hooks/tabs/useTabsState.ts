'use client'

import { useEffect } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import type { DocChange, DocRef } from '@/types/Doc'
import type { ScopeChange } from '@/types/Project'
import type { OpenTabs, Tab } from '@/types/Tab'
import {
  NO_TABS,
  tabsRemoved,
  parseStoredTabs,
  withDocOpened,
  withDocsMoved,
  withRepoTabsRenamed,
  withScopeRenamed,
  withScopesRemoved,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
} from '@/utils/Tabs'
import { keysWithin, onlyWithin } from '@/utils/Scopes'

const TABS_KEY = 'brood.tabs'

export function useTabsState(
  profile: string | null,
  scope: string | null,
  scopeChange: ScopeChange | null,
  docChange: DocChange | null,
  onTabsClosed: (closed: Tab[]) => void,
) {
  const [openTabs, setOpenTabs] = usePersistedState<OpenTabs>(TABS_KEY, NO_TABS, parseStoredTabs)

  useEffect(() => {
    if (scopeChange?.kind === 'renamed') setOpenTabs((current) => withScopeRenamed(current, scopeChange.from, scopeChange.to))
    if (scopeChange?.kind === 'removed') {
      onTabsClosed(keysWithin(openTabs.tabsByScope, scopeChange.scopes).flatMap((closing) => openTabs.tabsByScope[closing] ?? []))
      setOpenTabs((current) => withScopesRemoved(current, scopeChange.scopes))
    }
  }, [scopeChange])

  useEffect(() => {
    if (docChange === null) return
    const changed = docChange.scope
    if (docChange.kind === 'moved') return setOpenTabs((current) => withDocsMoved(current, changed, docChange))
    if (docChange.kind === 'repo-renamed') return setOpenTabs((current) => withRepoTabsRenamed(current, changed, docChange))
    const closing = tabsRemoved(openTabs.tabsByScope[changed] ?? [], docChange)
    onTabsClosed(closing)
    setOpenTabs((current) =>
      withTabsClosed(
        current,
        changed,
        closing.map((tab) => tab.id),
      ),
    )
  }, [docChange])

  const tabs = scope === null ? [] : (openTabs.tabsByScope[scope] ?? [])

  return {
    scope,
    tabsByScope: onlyWithin(openTabs.tabsByScope, profile),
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
