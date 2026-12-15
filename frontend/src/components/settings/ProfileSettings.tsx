'use client'

import { useState } from 'react'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useProfiles } from '@/hooks/profile/useProfiles'
import type { Profile } from '@/types/Profile'
import { PROFILE_COLORS } from '@/utils/profile/Colors'
import { THEMES } from '@/utils/profile/Themes'
import { Icon } from '@/components/icon/Icon'
import { ColorField } from './ColorField'
import { ThemePreview } from './ThemePreview'

function Form({ profile }: { profile: Profile }) {
  const profiles = useProfiles()
  const save = useAttempt()
  const [draft, setDraft] = useState({ name: profile.name, color: profile.color, theme: profile.theme })
  const name = draft.name.trim()
  const changes = { ...(name !== profile.name && { name }), ...(draft.color !== profile.color && { color: draft.color }), ...(draft.theme !== profile.theme && { theme: draft.theme }) }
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
      <div className="flex flex-col gap-[0.3rem] text-fg-faint">
        Theme
        <div role="radiogroup" aria-label="Theme" className="flex flex-col gap-px">
          {THEMES.map((theme) => (
            <button
              key={theme.id}
              type="button"
              role="radio"
              aria-checked={draft.theme === theme.id}
              onClick={() => edit({ theme: theme.id })}
              className="flex w-full cursor-pointer items-center gap-2 rounded-sm px-2 py-[0.4rem] text-left text-sm text-fg hover:bg-fg/6 aria-checked:bg-fg/6"
            >
              <ThemePreview theme={theme} />
              {theme.name}
              {draft.theme === theme.id && <Icon name="check" size={14} className="ml-auto text-fg-faint" />}
            </button>
          ))}
        </div>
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
