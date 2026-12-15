'use client'

import { useTabs } from '@/hooks/tabs/useTabs'
import type { TabOf } from '@/types/Tab'
import { TerminalView } from './TerminalView'

// A terminal's tab, whose shell has the tab's own id. The tab goes when its shell exits.
export function TerminalTab({ tab, shown }: { tab: TabOf<'terminal'>; shown: boolean }) {
  const tabs = useTabs()
  if (tabs.project === null) return null
  return <TerminalView session={tab.id} project={tabs.project} root={tab.root} agent={tab.agent} focused={shown} onExit={() => tabs.close([tab])} />
}
