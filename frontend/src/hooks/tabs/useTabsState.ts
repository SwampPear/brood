'use client'

import { useEffect } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { isRepoRoot, PROJECT_ROOT, type DocChange, type DocRef, type DocRoot } from '@/types/Doc'
import type { ScopeChange } from '@/types/Project'
import type { OpenTabs, Tab } from '@/types/Tab'
import {
  NO_TABS,
  selectedRootOf,
  tabsRemoved,
  tabsShownIn,
  tabsStranded,
  parseStoredTabs,
  withDocOpened,
  withDocsMoved,
  withRepoTabsRenamed,
  withScopeRenamed,
  withScopesRemoved,
  withRootSelected,
  withStrandedClosed,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
} from '@/utils/Tabs'
import { keysWithin } from '@/utils/Scopes'

const TABS_KEY = 'brood.tabs'

export function useTabsState(
  scope: string | null,
  scopeChange: ScopeChange | null,
  docChange: DocChange | null,
  onTabsClosed: (closed: Tab[]) => void,
  // The roots the project has now, empty until they have loaded.
  knownRoots: DocRoot[],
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

  const stranded = scope === null || knownRoots.length === 0 ? [] : tabsStranded(openTabs.tabsByScope[scope] ?? [], knownRoots)
  useEffect(() => {
    if (scope === null || stranded.length === 0) return
    onTabsClosed(stranded)
    setOpenTabs((current) => withStrandedClosed(current, scope, stranded, knownRoots))
  }, [scope, stranded.map((tab) => tab.id).join(' ')])

  const tabs = scope === null ? [] : (openTabs.tabsByScope[scope] ?? [])
  const chosen = scope === null ? PROJECT_ROOT : selectedRootOf(openTabs, scope)
  // A checkout taken away since it was chosen hands the strip to the project's first.
  const root = knownRoots.length === 0 || knownRoots.includes(chosen) ? chosen : (knownRoots.find(isRepoRoot) ?? PROJECT_ROOT)

  return {
    scope,
    tabsByScope: openTabs.tabsByScope,
    tabs,
    root,
    chosen,
    shown: tabsShownIn(tabs, root),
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
    selectRoot(chosenRoot: DocRoot) {
      if (scope !== null && chosenRoot !== chosen) setOpenTabs((current) => withRootSelected(current, scope, chosenRoot))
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
