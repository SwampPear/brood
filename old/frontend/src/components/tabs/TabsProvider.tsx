'use client'

import type { ReactNode } from 'react'
import { TabsContext } from '@/hooks/tabs/useTabs'
import { useTabsState } from '@/hooks/tabs/useTabsState'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Tab } from '@/types/Tab'
import { tabKindOf } from './TabKinds'

const closeEach = (closed: Tab[]) => closed.forEach((tab) => tabKindOf(tab).closed(tab))

export function TabsProvider({ children }: { children: ReactNode }) {
  const workspace = useWorkspace()
  const tabs = useTabsState(
    workspace.scope,
    workspace.scopeChange,
    workspace.docChange,
    closeEach,
    workspace.roots.map((tree) => tree.root),
  )
  return <TabsContext value={tabs}>{children}</TabsContext>
}
