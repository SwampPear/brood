'use client'

import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { ProfileMenu } from './ProfileMenu'

export function ProfileSwitcher() {
  const workspace = useWorkspace()
  const [adding, setAdding] = useState(false)

  return (
    <>
      <ProfileMenu profile={workspace.profile} profiles={workspace.profiles} onSelect={workspace.switchProfile} onAdd={() => setAdding(true)} />
      {adding && (
        <NamePrompt
          title="New Profile"
          confirmLabel="Create Profile"
          placeholder="you"
          onSubmit={workspace.createProfile}
          onClose={() => setAdding(false)}
        />
      )}
    </>
  )
}
