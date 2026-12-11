'use client'

import type { ReactNode } from 'react'
import { broodApi } from '@/api/BroodApi'
import type { IconName } from '@/components/core/icon/Icon'
import { AutomationView } from '@/components/automations/AutomationView'
import { DocView } from '@/components/doc/DocView'
import { InboxView } from '@/components/inbox/InboxView'
import { ProcedureView } from '@/components/procedures/ProcedureView'
import { displayName, iconFor } from '@/components/explorer/Files'
import { terminalAgentLookOf } from '@/components/terminal/TerminalAgentLooks'
import { TerminalSession } from '@/components/terminal/TerminalSession'
import { worktreeBranchOf } from '@/types/Doc'
import type { Tab, TabKindName } from '@/types/Tab'
import { forgetShell } from '@/utils/KnownShells'
import { basename } from '@/utils/Path'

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
      tab.mother
        ? 'Mother'
        : [tab.agent ? terminalAgentLookOf(tab.agent).label : 'Terminal', tab.root && worktreeBranchOf(tab.root)].filter(Boolean).join(' · '),
    icon: (tab) => (tab.mother ? 'crown' : tab.agent ? terminalAgentLookOf(tab.agent).icon : 'terminal'),
    Pane: ({ tab, project, active, drop }) => (
      <TerminalSession
        name={tab.id}
        project={project}
        root={tab.root}
        terminalAgent={tab.agent}
        mother={tab.mother}
        active={active}
        onExit={() => {
          forgetShell(tab.id)
          drop()
        }}
      />
    ),
    closed: (tab) => {
      forgetShell(tab.id)
      void broodApi.closeTerminal(tab.id).catch(() => {})
    },
  },
  doc: {
    label: (tab) => displayName(basename(tab.path)),
    icon: (tab) => iconFor(tab.path),
    Pane: ({ tab, project, active }) => <DocView project={project} root={tab.root} path={tab.path} shown={active} />,
    closed: () => {},
  },
  automation: {
    label: (tab) => tab.name,
    icon: () => 'bolt',
    Pane: ({ tab, project, drop }) => <AutomationView project={project} name={tab.name} drop={drop} />,
    closed: () => {},
  },
  procedure: {
    label: (tab) => tab.name,
    icon: () => 'workflow',
    Pane: ({ tab, project, drop }) => <ProcedureView project={project} name={tab.name} drop={drop} />,
    closed: () => {},
  },
  inbox: {
    label: () => 'Inbox',
    icon: () => 'inbox',
    Pane: ({ project }) => <InboxView project={project} />,
    closed: () => {},
  },
}

export const tabKindOf = <KindTab extends Tab>(tab: KindTab) => TAB_KINDS[tab.kind] as unknown as TabKind<KindTab>
