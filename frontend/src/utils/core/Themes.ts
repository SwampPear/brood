import type { Theme } from '@/types/Theme'

// Sand is also the @theme block in globals.css, which is what the page is drawn in before a profile has loaded.
export const SAND: Theme = {
  id: 'sand',
  name: 'Sand',
  scheme: 'light',
  colors: {
    'sand-50': '#fefcf8',
    'sand-100': '#fbf7ef',
    'sand-200': '#f6f0e4',
    'sand-300': '#ede4d3',
    'sand-400': '#dfd2bb',
    'sand-500': '#c4b394',
    'sand-600': '#8c7a5c',
    ink: '#2b2419',
    'ink-soft': '#4c4234',
    'ink-faint': '#6e624e',
    'opal-violet': '#c084fc',
    'opal-indigo': '#818cf8',
    'opal-cyan': '#22d3ee',
    'opal-mint': '#34d399',
    'opal-gold': '#b39051',
    'opal-rose': '#f472b6',
    danger: '#f85149',
  },
}

const INK: Theme = {
  id: 'ink',
  name: 'Ink',
  scheme: 'dark',
  colors: {
    'sand-50': '#161514',
    'sand-100': '#0f0e0d',
    'sand-200': '#0a0a09',
    'sand-300': '#1f1e1c',
    'sand-400': '#2e2c29',
    'sand-500': '#5e5a52',
    'sand-600': '#d8cbb0',
    ink: '#ece4d3',
    'ink-soft': '#c9c0ad',
    'ink-faint': '#9a917e',
    'opal-violet': '#c084fc',
    'opal-indigo': '#818cf8',
    'opal-cyan': '#22d3ee',
    'opal-mint': '#34d399',
    'opal-gold': '#fbbf24',
    'opal-rose': '#f472b6',
    danger: '#f85149',
  },
}

const GROOVY: Theme = {
  id: 'groovy',
  name: 'Groovy',
  scheme: 'dark',
  colors: {
    'sand-50': '#33231a',
    'sand-100': '#2a1c14',
    'sand-200': '#22160f',
    'sand-300': '#432f22',
    'sand-400': '#57402f',
    'sand-500': '#8a6a4e',
    'sand-600': '#e8c79a',
    ink: '#f6e7cc',
    'ink-soft': '#dcc7a5',
    'ink-faint': '#ad967a',
    'opal-violet': '#c48bd0',
    'opal-indigo': '#8a9be0',
    'opal-cyan': '#4fb8b0',
    'opal-mint': '#a3b85a',
    'opal-gold': '#f2b134',
    'opal-rose': '#f08a8f',
    danger: '#f85149',
  },
}

const SAGE: Theme = {
  id: 'sage',
  name: 'Sage',
  scheme: 'dark',
  colors: {
    'sand-50': '#1b211c',
    'sand-100': '#161b17',
    'sand-200': '#121613',
    'sand-300': '#252c26',
    'sand-400': '#323b33',
    'sand-500': '#5b6a5d',
    'sand-600': '#bfcdb9',
    ink: '#e2e8dc',
    'ink-soft': '#c3cbbd',
    'ink-faint': '#8f9a8a',
    'opal-violet': '#b79ad6',
    'opal-indigo': '#8f9bd6',
    'opal-cyan': '#6fb8b4',
    'opal-mint': '#8cbf8f',
    'opal-gold': '#d2b46a',
    'opal-rose': '#d6909f',
    danger: '#f85149',
  },
}

export const THEMES = [SAND, INK, GROOVY, SAGE]

// The opal hues as Sand paints them, for code that has to hand a colour to something outside a class.
export const OPAL_HUES = Object.entries(SAND.colors).flatMap(([slot, hue]) => (slot.startsWith('opal-') ? [hue] : []))

export const themeOf = (id: string) => THEMES.find((theme) => theme.id === id) ?? SAND

// The custom properties Tailwind's colour utilities read, so setting them on the root repaints every class at once.
export const cssVariablesOf = (theme: Theme): Record<string, string> =>
  Object.fromEntries(Object.entries(theme.colors).map(([slot, value]) => [`--color-${slot}`, value]))

// xterm paints on a canvas and cannot read CSS variables, so it is handed the colours themselves.
export const terminalThemeOf = (theme: Theme) => ({
  background: theme.colors['sand-50'],
  foreground: theme.colors.ink,
  cursor: theme.colors.ink,
  cursorAccent: theme.colors['sand-50'],
  selectionBackground: theme.colors['sand-300'],
})

// Monaco takes hex colours rather than CSS variables. The syntax colours are VS Code's own defaults for the scheme; the ground is the theme's.
export const editorPaintOf = (theme: Theme) => ({
  syntax: theme.scheme === 'dark' ? 'dark-plus' : 'light-plus',
  ground: theme.colors['sand-50'],
  caretLine: theme.colors['sand-100'],
})
