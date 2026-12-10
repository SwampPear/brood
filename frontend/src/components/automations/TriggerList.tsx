'use client'

import { Button } from '@/components/core/form/Button'
import { NameField } from '@/components/core/form/NameField'
import type { Trigger } from '@/types/Automation'

interface TriggerListProps {
  triggers: Trigger[]
  onChange: (triggers: Trigger[]) => void
}

export function TriggerList({ triggers, onChange }: TriggerListProps) {
  const replace = (index: number, next: Partial<Trigger>) =>
    onChange(triggers.map((trigger, at) => (at === index ? { ...trigger, ...next } : trigger)))

  return (
    <div className="flex flex-col gap-2 font-normal">
      {triggers.length > 0 && (
        <ul aria-label="Triggers" className="m-0 flex list-none flex-col gap-2 p-0">
          {triggers.map((trigger, index) => (
            <li key={index} className="flex items-center gap-2">
              <span className="w-12">Every</span>
              <div className="w-40">
                <NameField
                  label={`Trigger ${index + 1}`}
                  labelHidden
                  value={typeof trigger.config === 'string' ? trigger.config : (JSON.stringify(trigger.config) ?? '')}
                  onChange={(config) => replace(index, { config })}
                  refusal={null}
                  placeholder="24h"
                  autoFocus={false}
                  mono
                />
              </div>
              <Button onClick={() => onChange(triggers.filter((_, at) => at !== index))}>Remove</Button>
            </li>
          ))}
        </ul>
      )}
      <Button onClick={() => onChange([...triggers, { kind: 'every', config: '' }])}>Add Trigger</Button>
    </div>
  )
}
