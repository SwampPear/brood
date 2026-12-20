'use client'

import { useEffect } from 'react'
import { useProfiles } from '@/hooks/profile/useProfiles'
import { cssVariablesOf, themeOf } from '@/utils/profile/Themes'

// Paints the page in the open profile's theme.
export function useAppliedTheme() {
  const { profile } = useProfiles()
  const theme = themeOf(profile?.theme)
  useEffect(() => {
    const root = document.documentElement
    for (const [name, value] of Object.entries(cssVariablesOf(theme))) root.style.setProperty(name, value)
    root.style.colorScheme = theme.scheme
  }, [theme])
}
