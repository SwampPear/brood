import type { ReactNode } from 'react'
import { InboxButton } from '@/components/inbox/InboxButton'
import { MainColumn } from '@/components/layout/MainColumn'
import { Sidebar } from '@/components/layout/Sidebar'
import { TabPanes } from '@/components/tabs/TabPanes'
import { TabStrip } from '@/components/tabs/TabStrip'
import { TerminalPanels } from '@/components/terminal/TerminalPanel'

export default function WorkspaceLayout({ children }: { children: ReactNode }) {
  return (
    <>
      <Sidebar />
      <MainColumn leading={<TabStrip />} trailing={<InboxButton />}>
        <TabPanes>{children}</TabPanes>
        <TerminalPanels />
      </MainColumn>
    </>
  )
}
