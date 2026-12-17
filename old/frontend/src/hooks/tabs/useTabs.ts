'use client'

import { createContext, useContext } from 'react'
import type { useTabsState } from './useTabsState'

export type Tabs = ReturnType<typeof useTabsState>

export const TabsContext = createContext<Tabs | null>(null)

export function useTabs(): Tabs {
  const tabs = useContext(TabsContext)
  if (!tabs) throw new Error('useTabs needs a TabsProvider above it')
  return tabs
}
