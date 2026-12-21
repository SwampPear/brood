'use client'

import { useState } from 'react'
import { AgentsTree } from '@/components/agents/AgentsTree'
import { AutomationsTree } from '@/components/automations/AutomationsTree'
import { Container } from '@/components/core/Container'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { Icon } from '@/components/icon/Icon'
import { BranchMenu } from '@/components/explorer/BranchMenu'
import { Tree } from '@/components/explorer/Tree'
import { EmptyView } from '@/components/layout/EmptyView'
import { ProjectSwitcher } from '@/components/project/ProjectSwitcher'
import { InboxButton } from '@/components/inbox/InboxButton'
import { ProfilesProvider } from '@/components/profile/ProfilesProvider'
import { ProfileSwitcher } from '@/components/profile/ProfileSwitcher'
import { TabPanes } from '@/components/tabs/TabPanes'
import { TabsProvider } from '@/components/tabs/TabsProvider'
import { TabStrip } from '@/components/tabs/TabStrip'
import { PanelsProvider } from '@/components/terminal/PanelsProvider'
import { TerminalPanel } from '@/components/terminal/TerminalPanel'
import { useAppliedTheme } from '@/hooks/profile/useAppliedTheme'

function Themed() {
  useAppliedTheme()
  return null
}

export default function IndexPage() {
  const [explorerOpen, setExplorerOpen] = useState(false)

  return (
    <ProfilesProvider>
      <Themed />
      <TabsProvider>
        <PanelsProvider>
          <Container id="explorer-sidebar" hidden={!explorerOpen} className="flex w-72 shrink-0 flex-col gap-inset p-inset">
            <ProjectSwitcher />
            <AgentsTree />
            <AutomationsTree />
            <Tree />
          </Container>
          <div className="flex min-w-0 flex-1 flex-col gap-gutter">
            <Container bg={false} className="flex h-row shrink-0 items-center gap-gutter">
              <button
                type="button"
                className={`${ICON_BUTTON} size-row`}
                aria-label={explorerOpen ? 'Hide explorer' : 'Show explorer'}
                title={explorerOpen ? 'Hide explorer' : 'Show explorer'}
                aria-expanded={explorerOpen}
                aria-controls="explorer-sidebar"
                onClick={() => setExplorerOpen((open) => !open)}
              >
                <Icon name={explorerOpen ? 'chevron-left' : 'chevron-right'} size={14} />
              </button>
              <TabStrip />
              <BranchMenu />
              <ProfileSwitcher />
              <InboxButton />
            </Container>
            <TabPanes empty={<EmptyView />} />
            <TerminalPanel />
          </div>
        </PanelsProvider>
      </TabsProvider>
    </ProfilesProvider>
  )
}
