'use client'

import { useState } from 'react'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useProfiles } from '@/hooks/profile/useProfiles'
import type { Profile } from '@/types/Profile'
import { PROFILE_COLORS } from '@/utils/profile/Colors'
import { ColorField } from './ColorField'

function Form({ profile }: { profile: Profile }) {
  const profiles = useProfiles()
  const save = useAttempt()
  const [draft, setDraft] = useState({ name: profile.name, color: profile.color })
  const name = draft.name.trim()
  const changes = { ...(name !== profile.name && { name }), ...(draft.color !== profile.color && { color: draft.color }) }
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
      <div className="flex flex-col gap-[0.3rem] text-fg-faint">
        Color
        <ColorField label="Color" value={draft.color} colors={PROFILE_COLORS} onChange={(color) => edit({ color })} />
      </div>
      <Failure message={save.failure} />
      <Button form="profile-settings" disabled={!name || save.busy || Object.keys(changes).length === 0}>
        Save
      </Button>
    </form>
  )
}

// The open profile's settings: what it is called and the colour its initial wears.
export function ProfileSettings() {
  const { profile } = useProfiles()
  if (!profile) return <div className="p-inset text-xs text-fg/60">No profile is open.</div>
  // Keyed by the profile, so a draft made for one is not carried to the next.
  return (
    <div className="min-h-0 flex-1 overflow-auto px-6 pt-12 pb-24 text-xs">
      <div className="mx-auto w-full max-w-xl">
        <Form key={profile.name} profile={profile} />
      </div>
    </div>
  )
}
