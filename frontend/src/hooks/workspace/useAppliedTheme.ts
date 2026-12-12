'use client'

import { useEffect } from 'react'
import type { Theme } from '@/types/Theme'
import { cssVariablesOf } from '@/utils/core/Themes'

export function useAppliedTheme(theme: Theme) {
  useEffect(() => {
    const root = document.documentElement
    for (const [name, value] of Object.entries(cssVariablesOf(theme))) root.style.setProperty(name, value)
    root.style.colorScheme = theme.scheme
  }, [theme])
}
