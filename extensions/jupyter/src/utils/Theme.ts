import type { Theme } from '@/types/Theme'

// The one name Monaco and Shiki know the page's theme by.
export const THEME_NAME = 'brood'

// VS Code's own default syntax colours for the scheme.
export const syntaxOf = (theme: Theme) => (theme.theme === 'dark' ? 'dark-plus' : 'light-plus')

export function paintPage(theme: Theme) {
  const root = document.documentElement
  root.style.colorScheme = theme.theme
  for (const [slot, value] of Object.entries(theme.colors)) root.style.setProperty(`--color-${slot}`, value)
}
