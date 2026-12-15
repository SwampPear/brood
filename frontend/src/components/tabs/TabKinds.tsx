import type { ReactNode } from 'react'
import type { IconName } from '@/components/icon/Icon'
import type { Tab } from '@/types/Tab'
import { InboxView } from '@/components/inbox/InboxView'
import { ProjectSettings } from '@/components/settings/ProjectSettings'
import { ProfileSettings } from '@/components/settings/ProfileSettings'
import { basename } from '@/utils/core/Path'
import { displayName, iconFor } from '@/utils/file/Files'

interface TabKind<KindTab extends Tab> {
  label: (tab: KindTab) => string
  icon: (tab: KindTab) => IconName
  Pane: (props: { tab: KindTab }) => ReactNode
}

type TabKinds = { [Kind in Tab['kind']]: TabKind<Extract<Tab, { kind: Kind }>> }

// The one place that knows what a kind of tab is called, looks like and shows. The strip and the panes read it and name no kind.
const TAB_KINDS: TabKinds = {
  doc: {
    label: (tab) => displayName(basename(tab.path)),
    icon: (tab) => iconFor(tab.path),
    // Until the editor is ported, the file is only named.
    Pane: ({ tab }) => <div className="p-inset text-xs text-fg/60">{tab.path}</div>,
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
