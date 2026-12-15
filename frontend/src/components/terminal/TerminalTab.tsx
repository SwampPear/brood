'use client'

import { useTabs } from '@/hooks/tabs/useTabs'
import type { TabOf } from '@/types/Tab'
import { TerminalPanes } from './TerminalPanes'

// A terminal's tab, which goes when the last of its shells exits.
export function TerminalTab({ tab, shown }: { tab: TabOf<'terminal'>; shown: boolean }) {
  const { project } = useTabs()
  if (project === null) return null
  return <TerminalPanes tab={tab} project={project} shown={shown} />
}
