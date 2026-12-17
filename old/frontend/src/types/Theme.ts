export type ThemeSlot =
  | 'sand-50'
  | 'sand-100'
  | 'sand-200'
  | 'sand-300'
  | 'sand-400'
  | 'sand-500'
  | 'sand-600'
  | 'ink'
  | 'ink-soft'
  | 'ink-faint'
  | 'opal-violet'
  | 'opal-indigo'
  | 'opal-cyan'
  | 'opal-mint'
  | 'opal-gold'
  | 'opal-rose'
  | 'danger'

export type ColorScheme = 'light' | 'dark'

export interface Theme {
  id: string
  name: string
  scheme: ColorScheme
  colors: Record<ThemeSlot, string>
}
