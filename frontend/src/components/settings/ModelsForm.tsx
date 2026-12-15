'use client'

import { useState } from 'react'
import { ToolButton } from '@/components/core/ToolButton'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { Field } from '@/components/form/Field'
import { Select } from '@/components/form/Select'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useJson } from '@/hooks/core/useJson'
import type { ModelHost, ModelsChange, ModelsSettings } from '@/types/Models'
import { putJson } from '@/utils/core/Api'
import { changeOf, HOST_LOOKS, type ModelsDraft, NO_EDITS, ROLES } from '@/utils/settings/Models'

const PATH = '/api/models/settings'

const HOST_OPTIONS = Object.entries(HOST_LOOKS).map(([value, { label }]) => ({ value, label }))

// The two models brood asks for the person, where each is reached, and the keys they are asked with.
export function ModelsForm() {
  const { data: saved, error, reload } = useJson<ModelsSettings>(PATH, ['resync'])
  const save = useAttempt()
  const [draft, setDraft] = useState<ModelsDraft>(NO_EDITS)
  const change = saved && changeOf(draft, saved)
  const isComplete = ROLES.every(({ role }) => draft[role]?.model.trim() !== '')

  const edit = (next: Partial<ModelsDraft>) => {
    save.clear()
    setDraft((current) => ({ ...current, ...next }))
  }

  const send = (next: ModelsChange) =>
    save.attempt(async () => {
      await putJson<ModelsSettings>(PATH, next)
      await reload()
    })

  return (
    <form
      id="model-settings"
      className="flex flex-col gap-5"
      aria-label="Models"
      onSubmit={async (event) => {
        event.preventDefault()
        if (change && (await send(change))) setDraft(NO_EDITS)
      }}
    >
      <h2 className="m-0 text-xs font-semibold text-fg">Models</h2>
      <p className="m-0 text-fg/60">Brood asks these with your keys, at your cost. They are the same in every profile.</p>
      <Failure message={error} />
      {saved &&
        ROLES.map(({ role, label, hint, defaults }) => {
          const choice = draft[role] ?? saved[role]
          return (
            <div key={role} role="group" aria-label={label} className="flex flex-col gap-2">
              <span className="font-medium">{label}</span>
              <p className="m-0 text-fg/60">{hint}</p>
              <div className="flex items-start gap-3">
                <Field label="Host">
                  <Select
                    label="Host"
                    value={choice.host}
                    options={HOST_OPTIONS}
                    onChange={(host) => edit({ [role]: { host, model: defaults[host as ModelHost] ?? choice.model } })}
                  />
                </Field>
                <div className="min-w-0 flex-1">
                  <TextField
                    label="Model"
                    value={choice.model}
                    onChange={(model) => edit({ [role]: { ...choice, model } })}
                    placeholder={defaults[choice.host] ?? 'Its id there'}
                    autoFocus={false}
                    mono
                  />
                </div>
              </div>
            </div>
          )
        })}
      {saved && (
        <div role="group" aria-label="Keys" className="flex flex-col gap-3">
          <span className="font-medium">Keys</span>
          <p className="m-0 text-fg/60">
            Kept in brood’s user data folder, readable by you alone, and never shown again. Each goes to its own host only.
          </p>
          {saved.hosts.map(({ id, hasKey, baseUrl }) => {
            const { label, keyHint } = HOST_LOOKS[id]
            return (
              <div key={id} className="flex flex-col gap-2">
                <TextField
                  label={`${label} key`}
                  value={draft.keys[id] ?? ''}
                  onChange={(key) => edit({ keys: { ...draft.keys, [id]: key } })}
                  placeholder={hasKey ? 'Saved. Type another to replace it' : keyHint}
                  autoFocus={false}
                  mono
                  secret
                  optional
                  action={
                    hasKey && (
                      <ToolButton icon="trash" label={`Remove ${label} key`} disabled={save.busy} onClick={() => void send({ keys: { [id]: '' } })} />
                    )
                  }
                />
                {id === 'custom' && (
                  <TextField
                    label="Other base URL"
                    value={draft.baseUrl ?? baseUrl ?? ''}
                    onChange={(next) => edit({ baseUrl: next })}
                    placeholder="https://openrouter.ai/api/v1"
                    autoFocus={false}
                    mono
                    optional
                  />
                )}
              </div>
            )
          })}
        </div>
      )}
      <Failure message={save.failure} />
      <Button form="model-settings" disabled={!change || !isComplete || save.busy}>
        Save Models
      </Button>
    </form>
  )
}
