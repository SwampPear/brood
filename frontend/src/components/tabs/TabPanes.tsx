'use client'

import { useRef, type ReactNode } from 'react'
import { PANEL } from '@/components/core/surface/Panel'
import { useTabs } from '@/hooks/tabs/useTabs'
import { cx } from '@/utils/Cx'
import { projectOfScope } from '@/utils/Scopes'
import { tabKindOf } from './TabKinds'

export function TabPanes({ children }: { children: ReactNode }) {
  const tabs = useTabs()
  // A tab mounts the first time it is shown, so a terminal attaches to a pane that has been measured.
  const shown = useRef(new Set<string>())
  const open = new Set(Object.values(tabs.tabsByScope).flatMap((scopeTabs) => scopeTabs.map((tab) => tab.id)))
  shown.current = new Set([...shown.current, ...(tabs.activeId ? [tabs.activeId] : [])].filter((id) => open.has(id)))

  return (
    <>
      <div className="flex min-h-0 flex-1 flex-col" hidden={tabs.activeId !== null}>
        {children}
      </div>
      {Object.entries(tabs.tabsByScope).flatMap(([scope, scopeTabs]) =>
        scopeTabs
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
                <Pane tab={tab} project={projectOfScope(scope)} active={active} drop={() => tabs.dropped(scope, tab.id)} />
              </div>
            )
          }),
      )}
    </>
  )
}
