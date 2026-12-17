'use client'

import { useRef, type ReactNode } from 'react'
import { Container } from '@/components/core/Container'
import { useTabs } from '@/hooks/tabs/useTabs'
import { tabKindOf } from './TabKinds'

// What the main area is: the empty state when no tab is on show, else the pane of the tab that is.
export function TabPanes({ empty }: { empty: ReactNode }) {
  const tabs = useTabs()
  // A tab mounts the first time it is shown and stays, so what a pane holds survives picking another tab or checkout.
  const shown = useRef(new Set<string>())
  shown.current = new Set([...shown.current, ...(tabs.activeId ? [tabs.activeId] : [])].filter((id) => tabs.allTabs.some((tab) => tab.id === id)))

  return (
    <>
      <Container className="flex flex-1 p-inset" hidden={tabs.activeId !== null}>
        {empty}
      </Container>
      {tabs.allTabs
        .filter((tab) => shown.current.has(tab.id))
        // In an order no drag changes, since moving an element in the page can reload what it holds.
        .toSorted((one, other) => one.id.localeCompare(other.id))
        .map((tab) => {
          const { label, Pane } = tabKindOf(tab)
          return (
            <Container key={tab.id} className="flex flex-1 flex-col" hidden={tab.id !== tabs.activeId} role="tabpanel" aria-label={label(tab)}>
              <Pane tab={tab} shown={tab.id === tabs.activeId} />
            </Container>
          )
        })}
    </>
  )
}
