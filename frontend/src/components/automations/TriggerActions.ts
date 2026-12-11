import type { IconName } from '@/components/core/icon/Icon'
import type { MenuEntry } from '@/components/core/menu/Menu'
import type { Trigger, TriggerKind } from '@/types/Automation'
import { everyOf, SCHEDULE_UNITS } from '@/utils/automations/Schedule'

export const TRIGGER_KIND_LABELS: Record<TriggerKind, string> = {
  manual: 'Manual',
  every: 'Schedule',
}

const KIND_ICONS: Record<TriggerKind, IconName> = { every: 'clock', manual: 'bolt' }

// What Add Trigger offers: a schedule by its unit, or a run by hand.
export const addTriggerActions = (add: (trigger: Trigger) => void): MenuEntry[] => [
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
]
