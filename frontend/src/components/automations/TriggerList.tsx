'use client'

import { NameField } from '@/components/core/form/NameField'
import { Icon, type IconName } from '@/components/core/icon/Icon'
import { Menu } from '@/components/core/menu/Menu'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import type { Trigger, TriggerKind } from '@/types/Automation'
import { cx } from '@/utils/Cx'
import { TRIGGER_KIND_LABELS } from './TriggerField'

interface TriggerListProps {
  triggers: Trigger[]
  onChange: (triggers: Trigger[]) => void
}

const KIND_ICONS: Record<TriggerKind, IconName> = { every: 'clock', manual: 'bolt' }

const NEW_TRIGGERS: Trigger[] = [
  { kind: 'every', config: '24h' },
  { kind: 'manual', config: null },
]

const ROW = 'flex min-h-9 items-center gap-2 px-3 py-1'

export function TriggerList({ triggers, onChange }: TriggerListProps) {
  return (
    <div className="flex flex-col divide-y divide-ink/10 rounded-sm border border-ink/10 bg-ink/3 font-normal">
      {triggers.length > 0 && (
        <ul aria-label="Triggers" className="m-0 flex list-none flex-col divide-y divide-ink/10 p-0">
          {triggers.map((trigger, index) => (
            <li key={index} className={ROW}>
              <Icon name={KIND_ICONS[trigger.kind] ?? 'bolt'} size={14} className="shrink-0 opacity-60" />
              {TRIGGER_KIND_LABELS[trigger.kind] ?? trigger.kind}
              {trigger.kind === 'every' && (
                <div className="w-24">
                  <NameField
                    label={`Trigger ${index + 1}`}
                    labelHidden
                    value={typeof trigger.config === 'string' ? trigger.config : (JSON.stringify(trigger.config) ?? '')}
                    onChange={(config) => onChange(triggers.map((one, at) => (at === index ? { kind: 'every', config } : one)))}
                    refusal={null}
                    placeholder="24h"
                    autoFocus={false}
                    mono
                  />
                </div>
              )}
              <button
                type="button"
                aria-label={`Remove trigger ${index + 1}`}
                title="Remove"
                className={cx(ICON_BUTTON, 'cursor-pointer')}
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
        anchorClass={cx(ROW, 'w-full cursor-pointer text-ink/60 hover:bg-ink/4 hover:text-ink data-[state=open]:bg-ink/4 data-[state=open]:text-ink')}
        sections={[
          {
            actions: NEW_TRIGGERS.map((trigger) => ({
              id: trigger.kind,
              label: TRIGGER_KIND_LABELS[trigger.kind],
              icon: KIND_ICONS[trigger.kind],
              onSelect: () => onChange([...triggers, trigger]),
            })),
          },
        ]}
      >
        <Icon name="plus" size={14} className="shrink-0" />
        Add Trigger
      </Menu>
    </div>
  )
}
