export type ThemeSlot = 'surface' | 'surface-raised' | 'surface-hover' | 'border' | 'fg' | 'fg-muted' | 'fg-faint' | 'accent' | 'danger'

export interface Theme {
  id: string
  name: string
  scheme: 'light' | 'dark'
  colors: Record<ThemeSlot, string>
}
