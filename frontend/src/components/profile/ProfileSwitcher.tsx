'use client'

import { useState } from 'react'
import { TextPrompt } from '@/components/dialog/TextPrompt'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useProfiles } from '@/hooks/profile/useProfiles'
import { useTabs } from '@/hooks/tabs/useTabs'
import { ProfileMenu } from './ProfileMenu'

// The open profile and its menu, which goes to another, makes one, or opens its settings.
export function ProfileSwitcher() {
  const { profile, profiles, openProfile, create } = useProfiles()
  const { attempt } = useAttempt()
  const tabs = useTabs()
  const [adding, setAdding] = useState(false)

  return (
    <>
      <ProfileMenu
        profile={profile}
        profiles={profiles}
        onSelect={(name) => void attempt(() => openProfile(name))}
        onAdd={() => setAdding(true)}
        onSettings={tabs.openSettings}
      />
      {adding && (
        <TextPrompt title="New Profile" confirmLabel="Create Profile" placeholder="you" onSubmit={create} onClose={() => setAdding(false)} />
      )}
    </>
  )
}
