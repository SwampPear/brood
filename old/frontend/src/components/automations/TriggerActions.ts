import type { MenuEntry } from '@/components/core/menu/Menu'
import type { Trigger } from '@/types/Automation'
import type { Connector } from '@/types/Connector'
import { GITHUB_KIND, GITHUB_TRIGGERS, gitHubTriggerOf } from '@/utils/automations/GitHubTrigger'
import { everyOf, SCHEDULE_UNITS } from '@/utils/automations/Schedule'

export const TRIGGER_KIND_LABELS = {
  manual: 'Manual',
  every: 'Schedule',
  github: 'GitHub',
}

const KIND_ICONS = { every: 'clock', manual: 'bolt', github: 'plug' } as const

// What Add Trigger offers: a schedule by its unit, a run by hand, or what GitHub can start one on, once it is connected.
export const addTriggerActions = (connectors: Connector[], add: (trigger: Trigger) => void): MenuEntry[] => [
  {
    id: 'every',
    label: TRIGGER_KIND_LABELS.every,
    icon: KIND_ICONS.every,
    sections: [
      {
        actions: SCHEDULE_UNITS.map(({ unit, label }) => ({
          id: unit,
          label,
          onSelect: () => add({ kind: 'every', config: everyOf(1, unit) }),
        })),
      },
    ],
  },
  { id: 'manual', label: TRIGGER_KIND_LABELS.manual, icon: KIND_ICONS.manual, onSelect: () => add({ kind: 'manual', config: null }) },
  ...(connectors.some((connector) => connector.id === GITHUB_KIND && connector.account)
    ? [
        {
          id: GITHUB_KIND,
          label: TRIGGER_KIND_LABELS.github,
          icon: KIND_ICONS.github,
          sections: [{ actions: GITHUB_TRIGGERS.map(({ on, label }) => ({ id: on, label, onSelect: () => add(gitHubTriggerOf(on, '')) })) }],
        },
      ]
    : []),
]
