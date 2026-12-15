import type { ReactNode } from 'react'
import type { IconName } from '@/components/icon/Icon'
import type { Tab, TabOf } from '@/types/Tab'
import { DocView } from '@/components/doc/DocView'
import { InboxView } from '@/components/inbox/InboxView'
import { ProjectSettings } from '@/components/settings/ProjectSettings'
import { ProfileSettings } from '@/components/settings/ProfileSettings'
import { TerminalTab } from '@/components/terminal/TerminalTab'
import { AGENT_ICON, agentNameOf } from '@/utils/agents/Agents'
import { basename } from '@/utils/core/Path'
import { displayName, iconFor } from '@/utils/file/Files'
import { TERMINAL_AGENT_LOOKS } from '@/utils/terminal/TerminalAgents'

interface TabKind<KindTab extends Tab> {
  label: (tab: KindTab) => string
  icon: (tab: KindTab) => IconName
  Pane: (props: { tab: KindTab; shown: boolean }) => ReactNode // `shown` is whether the tab is the one on show; a pane stays mounted when it is not.
}

type TabKinds = { [Kind in Tab['kind']]: TabKind<TabOf<Kind>> }

// The one place that knows what a kind of tab is called, looks like and shows. The strip and the panes read it and name no kind.
const TAB_KINDS: TabKinds = {
  doc: {
    label: (tab) => displayName(basename(tab.path)),
    icon: (tab) => (agentNameOf(tab.root, tab.path) === null ? iconFor(tab.path) : AGENT_ICON),
    Pane: ({ tab, shown }) => <DocView key={`${tab.root}:${tab.path}`} root={tab.root} path={tab.path} shown={shown} />,
  },
  terminal: {
    label: (tab) => tab.watching ?? (tab.agent ? TERMINAL_AGENT_LOOKS[tab.agent].label : 'Terminal'),
    icon: (tab) => (tab.agent ? TERMINAL_AGENT_LOOKS[tab.agent].icon : 'terminal'),
    Pane: TerminalTab,
  },
  settings: {
    label: () => 'Profile Settings',
    icon: () => 'settings',
    Pane: ProfileSettings,
  },
  inbox: {
    label: () => 'Inbox',
    icon: () => 'inbox',
    Pane: InboxView,
  },
  'project-settings': {
    label: () => 'Project Settings',
    icon: () => 'settings',
    Pane: ProjectSettings,
  },
}

export const tabKindOf = (tab: Tab) => TAB_KINDS[tab.kind] as TabKind<Tab>
