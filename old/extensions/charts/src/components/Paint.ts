import type { ShapeKind, ShapeStyle } from '@/types/Chart'

export const NO_FILL = 'none'
export const OPAL_SLOTS = ['opal-violet', 'opal-indigo', 'opal-cyan', 'opal-mint', 'opal-gold', 'opal-rose'] as const

const DEFAULT_FILL_OF_KIND: Partial<Record<ShapeKind, string>> = { note: 'opal-gold', text: NO_FILL }

export const colorOf = (slot: string) => `var(--color-${slot})`

// A fill is a tint of its slot over the raised ground, as the automation builder tints a card, so text stays readable on every hue in light and dark.
export function fillOf(kind: ShapeKind, style: ShapeStyle): string {
  const slot = style.fill ?? DEFAULT_FILL_OF_KIND[kind]
  if (slot === undefined) return 'var(--color-raised)'
  if (slot === NO_FILL) return 'transparent'
  return `color-mix(in srgb, ${colorOf(slot)} 25%, var(--color-raised))`
}

export function strokeOf(kind: ShapeKind, style: ShapeStyle): string {
  if (style.stroke !== undefined) return colorOf(style.stroke)
  if (kind === 'text') return 'transparent'
  if (kind === 'note') return `color-mix(in srgb, ${colorOf('opal-gold')} 60%, transparent)`
  return 'color-mix(in srgb, var(--color-ink) 20%, transparent)'
}

export const DEFAULT_TEXT_SIZE = 12
export const DASHES = '6 4'
