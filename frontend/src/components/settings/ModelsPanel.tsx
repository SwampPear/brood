'use client'

import { useEffect, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Caption } from '@/components/core/form/Caption'
import { Failure } from '@/components/core/form/Failure'
import { FormColumn } from '@/components/core/form/FormColumn'
import { Icon } from '@/components/core/icon/Icon'
import { OptionsMenu } from '@/components/core/menu/OptionsMenu'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { HostSettings, ModelRole, ModelsSettings, ModelsSettingsChange } from '@/types/Models'
import { messageOf } from '@/utils/core/Errors'
import { DECISION_DEFAULTS, HOSTS, hostLabelOf, REASONING_DEFAULTS } from '@/utils/settings/ModelHosts'
import { ModelDialog } from './ModelDialog'
import { PanelRow, PanelTable } from './PanelTable'

const ROLES: { role: ModelRole; label: string; description: string; defaults: typeof DECISION_DEFAULTS }[] = [
  {
    role: 'decision',
    label: 'Decision Model',
    description: 'Answers the typed questions of extensions with the decide permission, choosing among what they offer.',
    defaults: DECISION_DEFAULTS,
  },
  {
    role: 'reasoning',
    label: 'Reasoning Model',
    description: 'Writes JSON in a schema for extensions with the generate permission, such as new or changed parts.',
    defaults: REASONING_DEFAULTS,
  },
]

type Editing = { kind: 'model'; role: ModelRole } | { kind: 'key'; host: HostSettings } | { kind: 'base-url' }

export function ModelsPanel() {
  const [saved, setSaved] = useState<ModelsSettings | null>(null)
  const [failure, setFailure] = useState<string | null>(null)
  const [editing, setEditing] = useState<Editing | null>(null)
  const acting = useRefusableSubmit()

  useEffect(() => {
    broodApi.modelsSettings().then(setSaved, (error) => setFailure(messageOf(error)))
  }, [])

  if (!saved) return <Failure message={failure} />

  const save = async (change: ModelsSettingsChange) => {
    setSaved(await broodApi.writeModelsSettings(change))
    return null
  }
  const hostOf = (id: string) => saved.hosts.find((host) => host.id === id)
  const role = editing?.kind === 'model' ? ROLES.find((one) => one.role === editing.role) : undefined

  return (
    <FormColumn>
      <Caption name="Models" hint="Extensions ask these through brood, with your keys, at your cost. No extension sees a key.">
        <PanelTable label="Models">
          {ROLES.map(({ role, label }) => {
            const choice = saved[role]
            return (
              <PanelRow
                key={role}
                icon={<Icon name="chip" size={18} />}
                label={label}
                hint={choice.model}
                meta={[hostLabelOf(choice.host), !hostOf(choice.host)?.hasKey && 'No key'].filter(Boolean).join(' · ')}
                actions={
                  <OptionsMenu
                    label={label}
                    sections={[
                      { actions: [{ id: 'edit', label: `Edit ${label}`, icon: 'pencil', onSelect: () => setEditing({ kind: 'model', role }) }] },
                    ]}
                  />
                }
              />
            )
          })}
        </PanelTable>
      </Caption>

      <Caption name="Hosts" hint="A key is saved in brood's user data folder, readable by you alone, and never shown again.">
        <PanelTable label="Hosts">
          {saved.hosts.map((host) => {
            const label = hostLabelOf(host.id)
            return (
              <PanelRow
                key={host.id}
                icon={<Icon name="settings" size={18} />}
                label={label}
                hint={host.id === 'custom' ? host.baseUrl || 'No base URL' : undefined}
                meta={host.hasKey ? 'Key saved' : 'No key'}
                actions={
                  <OptionsMenu
                    label={label}
                    sections={[
                      {
                        actions: [
                          {
                            id: 'key',
                            label: host.hasKey ? 'Replace Key' : 'Set Key',
                            icon: 'pencil',
                            onSelect: () => setEditing({ kind: 'key', host }),
                          },
                          ...(host.id === 'custom'
                            ? [{ id: 'base-url', label: 'Set Base URL', icon: 'pencil' as const, onSelect: () => setEditing({ kind: 'base-url' }) }]
                            : []),
                          ...(host.hasKey
                            ? [
                                {
                                  id: 'remove-key',
                                  label: 'Remove Key',
                                  icon: 'trash' as const,
                                  onSelect: () => void acting.run(() => save({ keys: { [host.id]: '' } })),
                                },
                              ]
                            : []),
                        ],
                      },
                    ]}
                  />
                }
              />
            )
          })}
        </PanelTable>
      </Caption>
      <Failure message={acting.refusal} />

      {editing?.kind === 'model' && role && (
        <ModelDialog
          title={`Edit ${role.label}`}
          description={role.description}
          choice={saved[role.role]}
          defaults={role.defaults}
          onSubmit={(choice) => save({ [role.role]: choice })}
          onClose={() => setEditing(null)}
        />
      )}
      {editing?.kind === 'key' && (
        <NamePrompt
          title={`${hostLabelOf(editing.host.id)} Key`}
          confirmLabel="Save"
          fieldLabel="API Key"
          mono
          secret
          placeholder={HOSTS.find((host) => host.id === editing.host.id)?.keyHint ?? ''}
          onSubmit={(key) => save({ keys: { [editing.host.id]: key } })}
          onClose={() => setEditing(null)}
        />
      )}
      {editing?.kind === 'base-url' && (
        <NamePrompt
          title="Other Host"
          description="Laid out as OpenRouter is: brood calls <base URL>/decisions and <base URL>/chat/completions."
          confirmLabel="Save"
          fieldLabel="Base URL"
          mono
          initialValue={hostOf('custom')?.baseUrl ?? ''}
          placeholder="https://openrouter.ai/api/v1"
          onSubmit={(customBaseUrl) => save({ customBaseUrl })}
          onClose={() => setEditing(null)}
        />
      )}
    </FormColumn>
  )
}
