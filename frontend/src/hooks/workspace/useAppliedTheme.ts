'use client'

import { useEffect } from 'react'
import { cssVariablesOf, SAND, themeOf } from '@/utils/core/Themes'

export function useAppliedTheme(themeId: string | null) {
  useEffect(() => {
    const theme = themeOf(themeId ?? SAND.id)
    const root = document.documentElement
    for (const [name, value] of Object.entries(cssVariablesOf(theme))) root.style.setProperty(name, value)
    root.style.colorScheme = theme.scheme
  }, [themeId])
}
