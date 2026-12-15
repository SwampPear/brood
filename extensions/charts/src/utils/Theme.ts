import type { Theme } from '@/types/Theme'

export function paintPage(theme: Theme) {
  const root = document.documentElement
  root.style.colorScheme = theme.theme
  for (const [slot, value] of Object.entries(theme.colors)) root.style.setProperty(`--color-${slot}`, value)
}
