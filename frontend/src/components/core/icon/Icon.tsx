import type { CSSProperties } from 'react'

interface IconSpec {
  d: string
  activeD?: string
  strokeWidth?: number
}

const STROKE = 1.75

const CARET = 'M4 10l8 6 8-6M12 10l0 0 0 0'
const CARET_ACTIVE = 'M4 10l8 6 8-6M6 5.5l6 4.5 6-4.5'

const ICONS = {
  'caret-down': { d: CARET, activeD: CARET_ACTIVE },
  book: { d: 'M6 3h12v18H6zM6 17h12' },
  check: { d: 'M5 12.5l4.5 4.5L19 7' },
  'folder-open': {
    d: 'M6 14l1.5-2.9A2 2 0 0 1 9.24 10H20a2 2 0 0 1 1.94 2.5l-1.54 6a2 2 0 0 1-1.95 1.5H4a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2h3.9a2 2 0 0 1 1.69.9l.81 1.2a2 2 0 0 0 1.67.9H18a2 2 0 0 1 2 2v2',
  },
  more: { d: 'M5 12h.5M11.75 12h.5M18.5 12h.5', strokeWidth: 3.5 },
  'chevron-left': { d: 'M15 6l-6 6 6 6' },
  'chevron-right': { d: 'M9 6l6 6-6 6' },
  clock: { d: 'M12 21a9 9 0 100-18 9 9 0 000 18zM12 7v5l3 2' },
  close: { d: 'M6 6l12 12M18 6L6 18' },
  settings: {
    d: 'M12 15a3 3 0 100-6 3 3 0 000 6zM9.7 3.3L14.3 3.3L14.6 6.1L15.8 6.7L18.4 5.6L20.7 9.7L18.5 11.3L18.5 12.7L20.7 14.3L18.4 18.4L15.8 17.3L14.6 17.9L14.3 20.7L9.7 20.7L9.4 17.9L8.2 17.3L5.6 18.4L3.3 14.3L5.5 12.7L5.5 11.3L3.3 9.7L5.6 5.6L8.2 6.7L9.4 6.1z',
  },
  user: { d: 'M12 12a4 4 0 100-8 4 4 0 000 8zM4 21a8 8 0 0116 0' },
  plus: { d: 'M12 5v14M5 12h14' },
  terminal: { d: 'M4 17l6-6-6-6M12 19h8' },
  file: {
    d: 'M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2zM14 2v5a1 1 0 0 0 1 1h5',
  },
  'file-text': {
    d: 'M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2zM14 2v5a1 1 0 0 0 1 1h5M10 9H8M16 13H8M16 17H8',
  },
  image: {
    d: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM9 7a2 2 0 1 0 0 4 2 2 0 1 0 0-4zM21 15l-3.086-3.086a2 2 0 0 0-2.828 0L6 21',
  },
} as const satisfies Record<string, IconSpec>

export type IconName = keyof typeof ICONS

interface IconProps {
  name: IconName
  size?: number
  strokeWidth?: number
  duration?: number
  className?: string
}

export function Icon({ name, size = 18, strokeWidth, duration = 280, className }: IconProps) {
  const { d, activeD, strokeWidth: weight }: IconSpec = ICONS[name]

  const morph = activeD ? ({ '--icon-d-rest': `path("${d}")`, '--icon-d-active': `path("${activeD}")` } as CSSProperties) : undefined

  const tween = activeD
    ? ({
        d: 'var(--icon-d, var(--icon-d-rest))',
        transition: `d var(--icon-duration, ${duration}ms) cubic-bezier(0.22, 1, 0.36, 1)`,
      } as CSSProperties)
    : undefined

  return (
    <svg
      className={className}
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={strokeWidth ?? weight ?? STROKE}
      strokeLinecap="round"
      strokeLinejoin="round"
      style={morph}
      aria-hidden="true"
    >
      <path d={d} style={tween} />
    </svg>
  )
}
