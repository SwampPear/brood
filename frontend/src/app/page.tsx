'use client'

import { AutomationsTree } from '@/components/automations/AutomationsTree'
import { Container } from '@/components/core/Container'
import { BranchMenu } from '@/components/explorer/BranchMenu'
import { NamedFilesTree } from '@/components/explorer/NamedFilesTree'
import { Tree } from '@/components/explorer/Tree'
import { EmptyView } from '@/components/layout/EmptyView'
import { LogBar } from '@/components/log/LogBar'
import { ProjectSwitcher } from '@/components/project/ProjectSwitcher'
import { InboxButton } from '@/components/inbox/InboxButton'
import { ProfileMenu } from '@/components/profile/ProfileMenu'
import { ProfilesProvider } from '@/components/profile/ProfilesProvider'
import { TabPanes } from '@/components/tabs/TabPanes'
import { TabsProvider } from '@/components/tabs/TabsProvider'
import { TabStrip } from '@/components/tabs/TabStrip'
import { PanelsProvider } from '@/components/terminal/PanelsProvider'
import { TerminalPanel } from '@/components/terminal/TerminalPanel'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useAppliedTheme } from '@/hooks/profile/useAppliedTheme'
import { useProfiles } from '@/hooks/profile/useProfiles'
import { useTabs } from '@/hooks/tabs/useTabs'
import { AGENT_FILES } from '@/utils/agents/Agents'

function OpenProfileMenu() {
  const { profile, profiles, openProfile } = useProfiles()
  const { attempt } = useAttempt()
  const tabs = useTabs()
  return (
    <ProfileMenu
      profile={profile}
      profiles={profiles}
      onSelect={(name) => void attempt(() => openProfile(name))}
      onAdd={() => {}}
      onSettings={tabs.openSettings}
    />
  )
}

function Themed() {
  useAppliedTheme()
  return null
}

export default function IndexPage() {
  return (
    <ProfilesProvider>
      <Themed />
      <TabsProvider>
        <PanelsProvider>
          <Container className="flex w-72 shrink-0 flex-col gap-inset p-inset">
            <ProjectSwitcher />
            <NamedFilesTree kind={AGENT_FILES} />
            <AutomationsTree />
            <Tree />
          </Container>
          <div className="flex min-w-0 flex-1 flex-col gap-gutter">
            <Container bg={false} className="flex h-row shrink-0 items-center gap-gutter">
              <TabStrip />
              <BranchMenu />
              <OpenProfileMenu />
              <InboxButton />
            </Container>
            <TabPanes empty={<EmptyView />} />
            <TerminalPanel />
            <LogBar />
          </div>
        </PanelsProvider>
      </TabsProvider>
    </ProfilesProvider>
  )
}
