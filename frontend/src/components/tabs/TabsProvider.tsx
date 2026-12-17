'use client'

import type { ReactNode } from 'react'
import { TabsContext } from '@/hooks/tabs/useTabs'
import { useTabsState } from '@/hooks/tabs/useTabsState'

export function TabsProvider({ children }: { children: ReactNode }) {
  return <TabsContext value={useTabsState()}>{children}</TabsContext>
}
