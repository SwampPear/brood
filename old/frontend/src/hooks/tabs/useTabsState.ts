'use client'

import { useEffect } from 'react'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { PROJECT_ROOT, type DocChange, type DocRef, type DocRoot } from '@/types/Doc'
import { isRepoRoot, isRootRemovedBy } from '@/utils/doc/Roots'
import type { Extension, ExtensionView } from '@/types/Extension'
import type { ScopeChange } from '@/types/Project'
import type { OpenTabs, SplitDirection, Tab, TabSide } from '@/types/Tab'
import {
  NO_TABS,
  selectedRootOf,
  tabsRemoved,
  tabsShownIn,
  parseStoredTabs,
  withAgentOpened,
  withInboxOpened,
  withAgentRenamed,
  withNamedTabOpened,
  withNamedTabRenamed,
  withDocOpened,
  withDocsMoved,
  withExtensionOpened,
  withRepoTabsRenamed,
  withScopeRenamed,
  withScopesRemoved,
  withRootSelected,
  rootOnShow,
  withTabMoved,
  withTabOpened,
  withTabPicked,
  withTabsClosed,
  withTerminalPaneClosed,
  withTerminalSplit,
  withTerminalSplitResized,
} from '@/utils/tabs/Tabs'
import { keysWithin } from '@/utils/core/Scopes'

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
    const stillKnown = changed === scope ? knownRoots.filter((root) => !isRootRemovedBy(docChange, root)) : []
    setOpenTabs((current) =>
      withTabsClosed(
        current,
        changed,
        closing.map((tab) => tab.id),
        stillKnown,
      ),
    )
  }, [docChange])

  const tabs = scope === null ? [] : (openTabs.tabsByScope[scope] ?? [])
  const activeId = scope === null ? null : (openTabs.activeByScope[scope] ?? null)
  const chosen = scope === null ? PROJECT_ROOT : selectedRootOf(openTabs, scope)
  const root = scope === null ? PROJECT_ROOT : rootOnShow(openTabs, scope, knownRoots)

  return {
    scope,
    tabsByScope: openTabs.tabsByScope,
    tabs,
    root,
    chosen,
    shown: tabsShownIn(tabs, root, knownRoots),
    activeId,
    activeTab: tabs.find((tab) => tab.id === activeId) ?? null,
    open(tab: Tab | ((current: OpenTabs) => Tab)) {
      if (scope === null) return
      setOpenTabs((current) => withTabOpened(current, scope, typeof tab === 'function' ? tab(current) : tab))
    },
    openDoc(ref: DocRef) {
      if (scope !== null) setOpenTabs((current) => withDocOpened(current, scope, ref))
    },
    openAgent(name: string) {
      if (scope !== null) setOpenTabs((current) => withAgentOpened(current, scope, name))
    },
    renameAgent(from: string, to: string) {
      if (scope !== null) setOpenTabs((current) => withAgentRenamed(current, scope, from, to))
    },
    openAutomation(name: string) {
      if (scope !== null) setOpenTabs((current) => withNamedTabOpened(current, scope, 'automation', name))
    },
    renameAutomation(from: string, to: string) {
      if (scope !== null) setOpenTabs((current) => withNamedTabRenamed(current, scope, 'automation', from, to))
    },
    openInbox() {
      if (scope !== null) setOpenTabs((current) => withInboxOpened(current, scope))
    },
    // A view that serves a checkout takes the one on show, else the project's first repo.
    openExtension(extension: Extension, view: ExtensionView) {
      if (scope === null) return
      const checkout = view.serves === 'checkout' ? (isRepoRoot(root) ? root : knownRoots.find(isRepoRoot)) : undefined
      setOpenTabs((current) =>
        withExtensionOpened(current, scope, {
          kind: 'extension',
          source: extension.source,
          extension: extension.name,
          view: view.id,
          title: view.title,
          icon: view.icon,
          ...(checkout && { root: checkout }),
        }),
      )
    },
    pick(id: string) {
      if (scope !== null) setOpenTabs((current) => withTabPicked(current, scope, id))
    },
    move(id: string, besideId: string, side: TabSide) {
      if (scope !== null) setOpenTabs((current) => withTabMoved(current, scope, id, besideId, side))
    },
    selectRoot(chosenRoot: DocRoot) {
      if (scope !== null && chosenRoot !== chosen) setOpenTabs((current) => withRootSelected(current, scope, chosenRoot))
    },
    close(closing: Tab[]) {
      if (scope === null) return
      const closingIds = closing.map((tab) => tab.id)
      setOpenTabs((current) => withTabsClosed(current, scope, closingIds, knownRoots))
      onTabsClosed(closing)
    },
    dropped(tabScope: string, id: string) {
      setOpenTabs((current) => withTabsClosed(current, tabScope, [id], tabScope === scope ? knownRoots : []))
    },
    splitTerminal(tabScope: string, id: string, session: string, direction: SplitDirection) {
      setOpenTabs((current) => withTerminalSplit(current, tabScope, id, session, direction))
    },
    resizeTerminalSplit(tabScope: string, id: string, path: string, ratio: number) {
      setOpenTabs((current) => withTerminalSplitResized(current, tabScope, id, path, ratio))
    },
    closeTerminalPane(tabScope: string, id: string, session: string) {
      setOpenTabs((current) => withTerminalPaneClosed(current, tabScope, id, session, tabScope === scope ? knownRoots : []))
    },
  }
}
