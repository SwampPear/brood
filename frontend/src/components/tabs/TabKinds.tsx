'use client'

import type { ReactNode } from 'react'
import { broodApi } from '@/api/BroodApi'
import type { IconName } from '@/components/core/icon/Icon'
import { agentLookOf } from '@/components/terminal/AgentLooks'
import { TerminalSession } from '@/components/terminal/TerminalSession'
import type { Tab, TabKindName } from '@/types/Tab'
import { forgetShell } from '@/utils/KnownShells'

interface TabKind<KindTab extends Tab> {
  label: (tab: KindTab) => string
  icon: (tab: KindTab) => IconName
  Pane: (props: { tab: KindTab; scope: string; active: boolean; drop: () => void }) => ReactNode
  closed: (tab: KindTab) => void
}

type TabKinds = { [Kind in TabKindName]: TabKind<Extract<Tab, { kind: Kind }>> }

const TAB_KINDS: TabKinds = {
  terminal: {
    label: (tab) => (tab.agent ? agentLookOf(tab.agent).label : 'Terminal'),
    icon: (tab) => (tab.agent ? agentLookOf(tab.agent).icon : 'terminal'),
    Pane: ({ tab, scope, active, drop }) => (
      <TerminalSession
        name={tab.id}
        project={scope}
        agent={tab.agent}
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
}

export const tabKindOf = <KindTab extends Tab>(tab: KindTab) => TAB_KINDS[tab.kind] as unknown as TabKind<KindTab>
