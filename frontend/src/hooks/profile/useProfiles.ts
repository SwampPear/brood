'use client'

import { createContext, useContext } from 'react'
import type { Profile, Profiles } from '@/types/Profile'
import { useJson } from '@/hooks/core/useJson'
import { postJson, putJson } from '@/utils/core/Api'
import { unusedColor } from '@/utils/profile/Colors'

// The profiles the daemon holds. A change is answered with the config it made, and the page reads again so every holder of it agrees.
export function useProfilesState() {
  const { data, error, reload } = useJson<Profiles>('/api/config', ['resync'])
  const profiles = data?.profiles ?? []

  return {
    profile: profiles.find((one) => one.name === data?.profile) ?? null,
    profiles,
    error,
    async openProfile(name: string) {
      await putJson<Profiles>('/api/profile', { name })
      await reload()
    },
    // Makes a profile in a colour no other wears, and opens it.
    async create(name: string) {
      await postJson<Profiles>('/api/profiles', { name, color: unusedColor(profiles) })
      await reload()
    },
    async update(name: string, changes: Partial<Profile>) {
      await putJson<Profiles>(`/api/profiles/${encodeURIComponent(name)}`, changes)
      await reload()
    },
  }
}

export type ProfilesState = ReturnType<typeof useProfilesState>

export const ProfilesContext = createContext<ProfilesState | null>(null)

export function useProfiles(): ProfilesState {
  const profiles = useContext(ProfilesContext)
  if (!profiles) throw new Error('useProfiles needs a ProfilesProvider above it')
  return profiles
}
