'use client'

import { useRef, type ReactNode } from 'react'
import { PANEL } from '@/components/core/surface/Panel'
import { useTabs } from '@/hooks/tabs/useTabs'
import { cx } from '@/utils/Cx'
import { tabKindOf } from './TabKinds'

export function TabPanes({ children }: { children: ReactNode }) {
  const tabs = useTabs()
  // A tab mounts the first time it is shown, so a terminal attaches to a pane that has been measured.
  const shown = useRef(new Set<string>())
  if (tabs.activeId) shown.current.add(tabs.activeId)

  return (
    <>
      <div className="flex min-h-0 flex-1 flex-col" hidden={tabs.activeId !== null}>
        {children}
      </div>
      {Object.entries(tabs.tabsByScope).flatMap(([scope, open]) =>
        open
          .filter((tab) => shown.current.has(tab.id))
          .map((tab) => {
            const { label, Pane } = tabKindOf(tab)
            const active = tab.id === tabs.activeId
            return (
              <div
                key={tab.id}
                className={cx(PANEL, 'flex min-h-0 flex-1 flex-col overflow-hidden')}
                hidden={!active}
                role="tabpanel"
                aria-label={label(tab)}
              >
                <Pane tab={tab} active={active} drop={() => tabs.dropped(scope, tab.id)} />
              </div>
            )
          }),
      )}
    </>
  )
}
