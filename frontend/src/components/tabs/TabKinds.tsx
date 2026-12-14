'use client'

import type { ReactNode } from 'react'
import { isIconName, type IconName } from '@/components/core/icon/Icon'
import { AgentView } from '@/components/agents/AgentView'
import { DocView } from '@/components/doc/DocView'
import { ExtensionPane } from '@/components/extensions/ExtensionPane'
import { InboxView } from '@/components/inbox/InboxView'
import { AutomationView } from '@/components/automations/AutomationView'
import { displayName, iconFor } from '@/components/explorer/Files'
import { terminalAgentLookOf } from '@/components/terminal/TerminalAgentLooks'
import { TerminalSession } from '@/components/terminal/TerminalSession'
import { worktreeBranchOf } from '@/utils/doc/Roots'
import type { Tab, TabKindName } from '@/types/Tab'
import { endShell, forgetShell } from '@/utils/terminal/KnownShells'
import { basename } from '@/utils/core/Path'

interface TabKind<KindTab extends Tab> {
  label: (tab: KindTab) => string
  icon: (tab: KindTab) => IconName
  Pane: (props: { tab: KindTab; project: string; active: boolean; drop: () => void }) => ReactNode
  closed: (tab: KindTab) => void
}

type TabKinds = { [Kind in TabKindName]: TabKind<Extract<Tab, { kind: Kind }>> }

const TAB_KINDS: TabKinds = {
  terminal: {
    label: (tab) =>
      [tab.agent ? terminalAgentLookOf(tab.agent).label : 'Terminal', tab.root && worktreeBranchOf(tab.root)].filter(Boolean).join(' · '),
    icon: (tab) => (tab.agent ? terminalAgentLookOf(tab.agent).icon : 'terminal'),
    Pane: ({ tab, project, active, drop }) => (
      <TerminalSession
        name={tab.id}
        project={project}
        root={tab.root}
        terminalAgent={tab.agent}
        active={active}
        onExit={() => {
          forgetShell(tab.id)
          drop()
        }}
      />
    ),
    closed: (tab) => endShell(tab.id),
  },
  doc: {
    label: (tab) => displayName(basename(tab.path)),
    icon: (tab) => iconFor(tab.path),
    Pane: ({ tab, project, active }) => <DocView project={project} root={tab.root} path={tab.path} shown={active} />,
    closed: () => {},
  },
  agent: {
    label: (tab) => tab.name,
    icon: () => 'bolt',
    Pane: ({ tab, project, drop }) => <AgentView project={project} name={tab.name} drop={drop} />,
    closed: () => {},
  },
  automation: {
    label: (tab) => tab.name,
    icon: () => 'workflow',
    Pane: ({ tab, project, drop }) => <AutomationView project={project} name={tab.name} drop={drop} />,
    closed: () => {},
  },
  inbox: {
    label: () => 'Inbox',
    icon: () => 'inbox',
    Pane: ({ project }) => <InboxView project={project} />,
    closed: () => {},
  },
  extension: {
    label: (tab) => tab.title,
    icon: (tab) => (isIconName(tab.icon) ? tab.icon : 'file'),
    Pane: ({ tab, project, active }) => <ExtensionPane tab={tab} project={project} active={active} />,
    closed: () => {},
  },
}

export const tabKindOf = <KindTab extends Tab>(tab: KindTab) => TAB_KINDS[tab.kind] as unknown as TabKind<KindTab>
