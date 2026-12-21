'use client'

import type { ReactNode } from 'react'
import { ProfilesContext, useProfilesState } from '@/hooks/profile/useProfiles'

export function ProfilesProvider({ children }: { children: ReactNode }) {
  return <ProfilesContext value={useProfilesState()}>{children}</ProfilesContext>
}
