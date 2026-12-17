import type { Theme } from '@/types/Theme'

// The four themes of the old app. Each old sand-200 ground is the surface, sand-50 the raised surface, sand-300 the hover, sand-400 the border, ink the foreground, and opal-violet the accent.
export const SAND: Theme = {
  id: 'sand',
  name: 'Sand',
  scheme: 'light',
  colors: {
    surface: '#f6f0e4',
    'surface-raised': '#fefcf8',
    'surface-hover': '#ede4d3',
    border: '#dfd2bb',
    fg: '#2b2419',
    'fg-muted': '#4c4234',
    'fg-faint': '#6e624e',
    accent: '#c084fc',
    danger: '#f85149',
  },
}

const INK: Theme = {
  id: 'ink',
  name: 'Ink',
  scheme: 'dark',
  colors: {
    surface: '#0a0a09',
    'surface-raised': '#161514',
    'surface-hover': '#1f1e1c',
    border: '#2e2c29',
    fg: '#ece4d3',
    'fg-muted': '#c9c0ad',
    'fg-faint': '#9a917e',
    accent: '#c084fc',
    danger: '#f85149',
  },
}

const GROOVY: Theme = {
  id: 'groovy',
  name: 'Groovy',
  scheme: 'dark',
  colors: {
    surface: '#22160f',
    'surface-raised': '#33231a',
    'surface-hover': '#432f22',
    border: '#57402f',
    fg: '#f6e7cc',
    'fg-muted': '#dcc7a5',
    'fg-faint': '#ad967a',
    accent: '#c48bd0',
    danger: '#f85149',
  },
}

const SAGE: Theme = {
  id: 'sage',
  name: 'Sage',
  scheme: 'dark',
  colors: {
    surface: '#121613',
    'surface-raised': '#1b211c',
    'surface-hover': '#252c26',
    border: '#323b33',
    fg: '#e2e8dc',
    'fg-muted': '#c3cbbd',
    'fg-faint': '#8f9a8a',
    accent: '#b79ad6',
    danger: '#f85149',
  },
}

export const THEMES = [SAND, INK, GROOVY, SAGE]

export const themeOf = (id: string | undefined) => THEMES.find((theme) => theme.id === id) ?? SAND

// xterm takes hex colours rather than CSS variables.
export const terminalPaintOf = ({ colors }: Theme) => ({
  background: colors['surface-raised'],
  foreground: colors.fg,
  cursor: colors.fg,
  cursorAccent: colors['surface-raised'],
  selectionBackground: colors['surface-hover'],
})

// The custom properties Tailwind's colour utilities read, so setting them on the root repaints every class at once.
export const cssVariablesOf = (theme: Theme): Record<string, string> =>
  Object.fromEntries(Object.entries(theme.colors).map(([slot, value]) => [`--color-${slot}`, value]))
