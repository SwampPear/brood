'use client'

import { Select } from '@/components/core/menu/Select'
import type { Trigger, TriggerKind } from '@/types/Automation'
import { ScheduleField } from './ScheduleField'

interface TriggerFieldProps {
  trigger: Trigger
  kindLabel: string
  everyLabel: string
  onChange: (trigger: Trigger) => void
}

export const TRIGGER_KIND_LABELS: Record<TriggerKind, string> = {
  manual: 'Manual',
  every: 'Schedule',
}

const KIND_OPTIONS = Object.entries(TRIGGER_KIND_LABELS).map(([value, label]) => ({ value, label }))

export function TriggerField({ trigger, kindLabel, everyLabel, onChange }: TriggerFieldProps) {
  return (
    <div className="flex items-center gap-2 font-normal">
      <div className="w-44">
        <Select
          label={kindLabel}
          value={trigger.kind}
          options={KIND_OPTIONS}
          onChange={(kind) => onChange(kind === 'manual' ? { kind: 'manual', config: null } : { kind: 'every', config: '24h' })}
        />
      </div>
      {trigger.kind === 'every' && (
        <ScheduleField label={everyLabel} every={trigger.config} onChange={(config) => onChange({ kind: 'every', config })} />
      )}
    </div>
  )
}
