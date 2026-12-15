'use client'

import { useState } from 'react'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { Field } from '@/components/form/Field'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useProfiles } from '@/hooks/profile/useProfiles'
import type { Profile } from '@/types/Profile'
import { PROFILE_COLORS } from '@/utils/profile/Colors'
import { ColorField } from './ColorField'
import { SettingsPage } from './SettingsPage'
import { ThemeField } from './ThemeField'

function Form({ profile }: { profile: Profile }) {
  const profiles = useProfiles()
  const save = useAttempt()
  const [draft, setDraft] = useState({ name: profile.name, color: profile.color, theme: profile.theme })
  const name = draft.name.trim()
  const changes = {
    ...(name !== profile.name && { name }),
    ...(draft.color !== profile.color && { color: draft.color }),
    ...(draft.theme !== profile.theme && { theme: draft.theme }),
  }
  const edit = (next: Partial<typeof draft>) => {
    save.clear()
    setDraft((current) => ({ ...current, ...next }))
  }

  return (
    <form
      id="profile-settings"
      className="flex max-w-80 flex-col gap-5"
      onSubmit={(event) => {
        event.preventDefault()
        void save.attempt(() => profiles.update(profile.name, changes))
      }}
    >
      <TextField label="Name" value={draft.name} onChange={(next) => edit({ name: next })} placeholder="you" autoFocus={false} />
      <Field label="Color">
        <ColorField label="Color" value={draft.color} colors={PROFILE_COLORS} onChange={(color) => edit({ color })} />
      </Field>
      <Field label="Theme">
        <ThemeField value={draft.theme} onChange={(theme) => edit({ theme })} />
      </Field>
      <Failure message={save.failure} />
      <Button form="profile-settings" disabled={!name || save.busy || Object.keys(changes).length === 0}>
        Save
      </Button>
    </form>
  )
}

// The open profile's settings: what it is called, the colour its initial wears and the theme it is painted in.
export function ProfileSettings() {
  const { profile } = useProfiles()
  // Keyed by the profile, so a draft made for one is not carried to the next.
  return <SettingsPage missing={profile ? undefined : 'No profile is open.'}>{profile && <Form key={profile.name} profile={profile} />}</SettingsPage>
}
