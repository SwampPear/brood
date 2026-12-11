'use client'

import { NameField } from '@/components/core/form/NameField'
import { Select } from '@/components/core/menu/Select'
import type { Trigger, TriggerKind } from '@/types/Automation'

interface TriggerFieldProps {
  trigger: Trigger
  kindLabel: string
  everyLabel: string
  onChange: (trigger: Trigger) => void
}

export const TRIGGER_KIND_LABELS: Record<TriggerKind, string> = {
  manual: 'Manual',
  every: 'Every',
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
        <div className="w-24">
          <NameField
            label={everyLabel}
            labelHidden
            value={typeof trigger.config === 'string' ? trigger.config : (JSON.stringify(trigger.config) ?? '')}
            onChange={(config) => onChange({ kind: 'every', config })}
            refusal={null}
            placeholder="24h"
            autoFocus={false}
            mono
          />
        </div>
      )}
    </div>
  )
}
