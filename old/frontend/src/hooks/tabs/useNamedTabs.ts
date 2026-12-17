'use client'

import type { NamedTabKind } from '@/types/Tab'
import { useTabs } from './useTabs'

// The open tabs of one kind of named file, a draft not yet saved among them.
export function useNamedTabs(kind: NamedTabKind) {
  const tabs = useTabs()
  return {
    names: tabs.tabs.flatMap((tab) => (tab.kind === kind ? [tab.name] : [])),
    shownName: tabs.activeTab?.kind === kind ? tabs.activeTab.name : null,
    open: kind === 'agent' ? tabs.openAgent : tabs.openAutomation,
    rename: kind === 'agent' ? tabs.renameAgent : tabs.renameAutomation,
  }
}
