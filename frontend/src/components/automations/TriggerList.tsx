'use client'

import { Icon, type IconName } from '@/components/core/icon/Icon'
import { Menu, type MenuSection } from '@/components/core/menu/Menu'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import type { Trigger, TriggerKind } from '@/types/Automation'
import { cx } from '@/utils/Cx'
import { everyOf, SCHEDULE_UNITS } from '@/utils/Schedule'
import { ScheduleField } from './ScheduleField'

interface TriggerListProps {
  triggers: Trigger[]
  onChange: (triggers: Trigger[]) => void
}

export const TRIGGER_KIND_LABELS: Record<TriggerKind, string> = {
  manual: 'Manual',
  every: 'Schedule',
}

const KIND_ICONS: Record<TriggerKind, IconName> = { every: 'clock', manual: 'bolt' }

export const TRIGGER_BOX = 'flex flex-col divide-y divide-ink/10 rounded-sm border border-ink/10 bg-ink/3 font-normal'

export const TRIGGER_ROW = 'flex min-h-9 items-center gap-2 px-3 py-1'

interface TriggerSummaryProps {
  trigger: Trigger
  // Names the schedule's fields.
  label: string
  onChange: (trigger: Trigger) => void
}

export function TriggerSummary({ trigger, label, onChange }: TriggerSummaryProps) {
  return (
    <>
      <Icon name={KIND_ICONS[trigger.kind] ?? 'bolt'} size={14} className="shrink-0 opacity-60" />
      {TRIGGER_KIND_LABELS[trigger.kind] ?? trigger.kind}
      {trigger.kind === 'every' && <ScheduleField label={label} every={trigger.config} onChange={(config) => onChange({ kind: 'every', config })} />}
    </>
  )
}

// What Add Trigger offers: a schedule by its unit, or a run by hand.
export const addTriggerSections = (add: (trigger: Trigger) => void): MenuSection[] => [
  {
    actions: [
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
    ],
  },
]

export function TriggerList({ triggers, onChange }: TriggerListProps) {
  const add = (trigger: Trigger) => onChange([...triggers, trigger])

  return (
    <div className={TRIGGER_BOX}>
      {triggers.length > 0 && (
        <ul aria-label="Triggers" className="m-0 flex list-none flex-col divide-y divide-ink/10 p-0">
          {triggers.map((trigger, index) => (
            <li key={index} className={TRIGGER_ROW}>
              <TriggerSummary
                trigger={trigger}
                label={`Trigger ${index + 1}`}
                onChange={(next) => onChange(triggers.map((one, at) => (at === index ? next : one)))}
              />
              <button
                type="button"
                aria-label={`Remove trigger ${index + 1}`}
                title="Remove"
                className={cx(ICON_BUTTON, 'ml-auto cursor-pointer')}
                onClick={() => onChange(triggers.filter((_, at) => at !== index))}
              >
                <Icon name="trash" size={14} />
              </button>
            </li>
          ))}
        </ul>
      )}
      <Menu
        label="Add Trigger"
        anchorClass={cx(
          TRIGGER_ROW,
          'w-full cursor-pointer text-ink/60 hover:bg-ink/4 hover:text-ink data-[state=open]:bg-ink/4 data-[state=open]:text-ink',
        )}
        sections={addTriggerSections(add)}
      >
        <Icon name="plus" size={14} className="shrink-0" />
        Add Trigger
      </Menu>
    </div>
  )
}
