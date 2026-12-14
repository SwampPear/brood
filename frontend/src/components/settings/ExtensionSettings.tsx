'use client'

import { useEffect, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { Caption } from '@/components/core/form/Caption'
import { Failure } from '@/components/core/form/Failure'
import { FormColumn } from '@/components/core/form/FormColumn'
import { NumberField } from '@/components/core/form/NumberField'
import { Switch } from '@/components/core/form/Switch'
import { Select } from '@/components/core/menu/Select'
import { IconButton } from '@/components/core/surface/IconButton'
import type { Extension, ExtensionSetting, ExtensionSettings as SavedSettings } from '@/types/Extension'
import { messageOf } from '@/utils/core/Errors'

interface ExtensionSettingsProps {
  extension: Extension & { settings: ExtensionSetting[] }
  onBack: () => void
}

interface SettingFieldProps {
  setting: ExtensionSetting
  value: unknown
  onSave: (value: unknown) => void
}

const TEXT_FIELD =
  'w-full max-w-80 rounded-sm bg-ink/6 px-[0.4rem] py-[0.25rem] font-medium text-ink outline-none placeholder:text-ink/30 focus:bg-ink/9'

// A whole number is saved once it is one the setting takes; a string when the field is left or Enter is pressed.
function SettingField({ setting, value, onSave }: SettingFieldProps) {
  const [draft, setDraft] = useState(String(value))
  useEffect(() => setDraft(String(value)), [value])
  switch (setting.type) {
    case 'boolean':
      return <Switch label={setting.title} labelHidden checked={value === true} onChange={onSave} />
    case 'choice':
      return (
        <div className="max-w-80">
          <Select
            label={setting.title}
            value={String(value)}
            options={setting.options.map((option) => ({ value: option.value, label: option.title }))}
            onChange={onSave}
          />
        </div>
      )
    case 'number': {
      const chosen = Number(draft)
      const fits = draft.trim() !== '' && Number.isInteger(chosen) && chosen >= setting.min && chosen <= setting.max
      return (
        <NumberField
          label={setting.title}
          value={draft}
          min={setting.min}
          max={setting.max}
          invalid={!fits}
          onChange={(next) => {
            setDraft(next)
            const number = Number(next)
            if (next.trim() !== '' && Number.isInteger(number) && number >= setting.min && number <= setting.max) onSave(number)
          }}
        />
      )
    }
    case 'string':
      return (
        <input
          className={TEXT_FIELD}
          aria-label={setting.title}
          value={draft}
          onChange={(event) => setDraft(event.target.value)}
          onBlur={() => draft !== value && onSave(draft)}
          onKeyDown={(event) => event.key === 'Enter' && event.currentTarget.blur()}
        />
      )
  }
}

export function ExtensionSettings({ extension, onBack }: ExtensionSettingsProps) {
  const [saved, setSaved] = useState<SavedSettings | null>(null)
  const [failure, setFailure] = useState<string | null>(null)

  useEffect(() => {
    broodApi.extensionSettings(extension.source, extension.name).then(setSaved, (error) => setFailure(messageOf(error)))
  }, [extension.source, extension.name])

  const save = async (id: string, value: unknown) => {
    const before = saved?.[id]
    setSaved((current) => ({ ...current, [id]: value }))
    try {
      await broodApi.writeExtensionSettings(extension.source, extension.name, { [id]: value })
      setFailure(null)
    } catch (error) {
      setSaved((current) => ({ ...current, [id]: before }))
      setFailure(messageOf(error))
    }
  }

  return (
    <FormColumn>
      <div className="flex items-center gap-[0.4rem] font-semibold text-ink">
        <IconButton icon="chevron-left" label="All extensions" title="All extensions" onClick={onBack} />
        {extension.title}
      </div>
      <Failure message={failure} />
      {saved &&
        extension.settings.map((setting) => (
          <Caption key={setting.id} name={setting.title} hint={setting.description}>
            <SettingField setting={setting} value={saved[setting.id]} onSave={(value) => void save(setting.id, value)} />
          </Caption>
        ))}
    </FormColumn>
  )
}
