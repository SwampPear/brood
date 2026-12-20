'use client'

import { useTabs } from '@/hooks/tabs/useTabs'
import type { TabOf } from '@/types/Tab'
import { TerminalPanes } from './TerminalPanes'
import { TerminalView } from './TerminalView'

// A terminal's tab, which goes when the last of its shells exits.
export function TerminalTab({ tab, shown }: { tab: TabOf<'terminal'>; shown: boolean }) {
  const { project, close } = useTabs()
  if (project === null) return null
  if (tab.watching !== undefined)
    return <TerminalView session={tab.id} project={project} root={tab.root} resumeOnly focused={shown} onExit={() => close([tab])} />
  return <TerminalPanes tab={tab} project={project} shown={shown} />
}
