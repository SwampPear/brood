'use client'

import { useState } from 'react'
import { OptionsMenu } from '@/components/core/OptionsMenu'
import { TextPrompt } from '@/components/dialog/TextPrompt'
import { Failure } from '@/components/form/Failure'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useJson } from '@/hooks/core/useJson'
import type { ModelHost, ModelRole, ModelsChange, ModelsSettings } from '@/types/Models'
import { putJson } from '@/utils/core/Api'
import { menuOf, section } from '@/utils/core/Menus'
import { HOST_LOOKS, ROLES } from '@/utils/settings/Models'
import { ModelDialog } from './ModelDialog'
import { PanelRow, PanelTable } from './PanelTable'

const PATH = '/api/models/settings'

type Editing = { kind: 'model'; role: ModelRole } | { kind: 'key'; host: ModelHost } | { kind: 'base-url' }

// The two models brood asks for the person, where each is reached, and the keys they are asked with.
export function ModelsPanel() {
  const { data: saved, error, reload } = useJson<ModelsSettings>(PATH, ['resync'])
  const removal = useAttempt()
  const [editing, setEditing] = useState<Editing | null>(null)
  if (!saved) return <Failure message={error} />

  const save = async (change: ModelsChange) => {
    await putJson<ModelsSettings>(PATH, change)
    await reload()
  }
  const close = () => setEditing(null)
  const hostOf = (id: ModelHost) => saved.hosts.find((host) => host.id === id)
  const editedRole = editing?.kind === 'model' ? ROLES.find(({ role }) => role === editing.role) : undefined

  return (
    <>
      <p className="m-0 text-fg/60">Brood asks these with your keys, at your cost. They are the same in every profile.</p>
      <PanelTable label="Models">
        {ROLES.map(({ role, label }) => {
          const { host, model } = saved[role]
          return (
            <PanelRow
              key={role}
              icon="chip"
              label={label}
              hint={model}
              meta={hostOf(host)?.hasKey ? HOST_LOOKS[host].label : `${HOST_LOOKS[host].label} · No key`}
              actions={
                <OptionsMenu
                  label={`Options for ${label}`}
                  sections={menuOf(section({ id: 'edit', label: 'Edit Model', icon: 'pencil', onSelect: () => setEditing({ kind: 'model', role }) }))}
                />
              }
            />
          )
        })}
      </PanelTable>

      <h3 className="m-0 mt-2 text-xs font-semibold text-fg">Hosts</h3>
      <p className="m-0 text-fg/60">
        Keys are kept in brood’s user data folder, readable by you alone, and never shown again. Each goes to its own host only.
      </p>
      <PanelTable label="Hosts">
        {saved.hosts.map(({ id, hasKey, baseUrl }) => {
          const { label } = HOST_LOOKS[id]
          return (
            <PanelRow
              key={id}
              icon="plug"
              label={label}
              hint={id === 'custom' ? baseUrl || 'No base URL' : undefined}
              meta={hasKey ? 'Key saved' : 'No key'}
              actions={
                <OptionsMenu
                  label={`Options for ${label}`}
                  sections={menuOf(
                    section(
                      { id: 'key', label: hasKey ? 'Replace Key' : 'Set Key', icon: 'pencil', onSelect: () => setEditing({ kind: 'key', host: id }) },
                      id === 'custom' && { id: 'base-url', label: 'Set Base URL', icon: 'pencil', onSelect: () => setEditing({ kind: 'base-url' }) },
                      hasKey && {
                        id: 'remove-key',
                        label: 'Remove Key',
                        icon: 'trash',
                        onSelect: () => void removal.attempt(() => save({ keys: { [id]: '' } })),
                      },
                    ),
                  )}
                />
              }
            />
          )
        })}
      </PanelTable>
      <Failure message={removal.failure ?? error} />

      {editedRole && (
        <ModelDialog
          title={`Edit ${editedRole.label}`}
          description={editedRole.hint}
          choice={saved[editedRole.role]}
          defaults={editedRole.defaults}
          onSubmit={(choice) => save({ [editedRole.role]: choice })}
          onClose={close}
        />
      )}
      {editing?.kind === 'key' && (
        <TextPrompt
          title={`${HOST_LOOKS[editing.host].label} Key`}
          label="Key"
          confirmLabel="Save"
          placeholder={HOST_LOOKS[editing.host].keyHint}
          secret
          onSubmit={(key) => save({ keys: { [editing.host]: key } })}
          onClose={close}
        />
      )}
      {editing?.kind === 'base-url' && (
        <TextPrompt
          title="Other Host"
          description="A host laid out as OpenRouter is."
          label="Base URL"
          confirmLabel="Save"
          initialValue={hostOf('custom')?.baseUrl ?? ''}
          placeholder="https://openrouter.ai/api/v1"
          optional
          onSubmit={(customBaseUrl) => save({ customBaseUrl })}
          onClose={close}
        />
      )}
    </>
  )
}
