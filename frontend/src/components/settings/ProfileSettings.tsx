'use client'

import { useState } from 'react'
import { Button } from '@/components/form/Button'
import { Failure } from '@/components/form/Failure'
import { Field } from '@/components/form/Field'
import { TextField } from '@/components/form/TextField'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useProfiles } from '@/hooks/profile/useProfiles'
import type { Profile } from '@/types/Profile'
import type { TerminalAgentId } from '@/types/Terminal'
import { PROFILE_COLORS } from '@/utils/profile/Colors'
import { ColorField } from './ColorField'
import { ModelsForm } from './ModelsForm'
import { SettingsPage } from './SettingsPage'
import { TerminalAgentsField } from './TerminalAgentsField'
import { ThemeField } from './ThemeField'

// The edits that differ from what is saved, or null when none do.
function changed<Value>(edits: Partial<Record<TerminalAgentId, Value>>, saved: (id: TerminalAgentId) => Value) {
  const kept = Object.entries(edits).filter(([id, value]) => value !== saved(id as TerminalAgentId))
  return kept.length > 0 ? Object.fromEntries(kept) : null
}

function Form({ profile }: { profile: Profile }) {
  const profiles = useProfiles()
  const save = useAttempt()
  const [draft, setDraft] = useState({
    name: profile.name,
    color: profile.color,
    theme: profile.theme,
    commands: {} as Profile['terminalAgentCommands'],
    nudges: {} as Profile['nudges'],
  })
  const name = draft.name.trim()
  const commands = changed(draft.commands, (id) => profile.terminalAgentCommands[id] ?? '')
  const nudges = changed(draft.nudges, (id) => profile.nudges[id] ?? true)
  const changes = {
    ...(name !== profile.name && { name }),
    ...(draft.color !== profile.color && { color: draft.color }),
    ...(draft.theme !== profile.theme && { theme: draft.theme }),
    ...(commands && { terminalAgentCommands: commands }),
    ...(nudges && { nudges }),
  }
  const edit = (next: Partial<typeof draft>) => {
    save.clear()
    setDraft((current) => ({ ...current, ...next }))
  }

  return (
    <form
      id="profile-settings"
      className="flex flex-col gap-5"
      onSubmit={(event) => {
        event.preventDefault()
        void save.attempt(async () => {
          await profiles.update(profile.name, changes)
          setDraft((current) => ({ ...current, commands: {}, nudges: {} })) // So a cleared line shows the default it went back to.
        })
      }}
    >
      <div className="flex max-w-80 flex-col gap-5">
        <TextField label="Name" value={draft.name} onChange={(next) => edit({ name: next })} placeholder="you" autoFocus={false} />
        <Field label="Color">
          <ColorField label="Color" value={draft.color} colors={PROFILE_COLORS} onChange={(color) => edit({ color })} />
        </Field>
        <Field label="Theme">
          <ThemeField value={draft.theme} onChange={(theme) => edit({ theme })} />
        </Field>
      </div>
      <TerminalAgentsField
        commands={{ ...profile.terminalAgentCommands, ...draft.commands }}
        nudges={{ ...profile.nudges, ...draft.nudges }}
        onCommand={(id, command) => edit({ commands: { ...draft.commands, [id]: command } })}
        onNudges={(id, on) => edit({ nudges: { ...draft.nudges, [id]: on } })}
      />
      <Failure message={save.failure} />
      <Button form="profile-settings" disabled={!name || save.busy || Object.keys(changes).length === 0}>
        Save
      </Button>
    </form>
  )
}

// The open profile's settings: what it is called, the colour its initial wears, the theme it is painted in and how its agents are opened. The models under them are the person's, the same in every profile.
export function ProfileSettings() {
  const { profile } = useProfiles()
  // Keyed by the profile, so a draft made for one is not carried to the next.
  return (
    <SettingsPage missing={profile ? undefined : 'No profile is open.'}>
      {profile && <Form key={profile.name} profile={profile} />}
      {profile && <ModelsForm />}
    </SettingsPage>
  )
}
