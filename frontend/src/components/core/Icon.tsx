import type { CSSProperties } from 'react'

interface IconSpec {
  d: string
  activeD?: string
}

const STROKE = 1.75

const CARET = 'M4 10l8 6 8-6M12 10l0 0 0 0'
const CARET_ACTIVE = 'M4 10l8 6 8-6M6 5.5l6 4.5 6-4.5'

const ICONS = {
  'caret-down': { d: CARET, activeD: CARET_ACTIVE },
  book: { d: 'M6 3h12v18H6zM6 17h12' },
  check: { d: 'M5 12.5l4.5 4.5L19 7' },
  close: { d: 'M6 6l12 12M18 6L6 18' },
  plus: { d: 'M12 5v14M5 12h14' },
  file: {
    d: 'M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2zM14 2v5a1 1 0 0 0 1 1h5',
  },
  'file-text': {
    d: 'M6 22a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h8a2.4 2.4 0 0 1 1.704.706l3.588 3.588A2.4 2.4 0 0 1 20 8v12a2 2 0 0 1-2 2zM14 2v5a1 1 0 0 0 1 1h5M10 9H8M16 13H8M16 17H8',
  },
  image: {
    d: 'M5 3h14a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM9 7a2 2 0 1 0 0 4 2 2 0 1 0 0-4zM21 15l-3.086-3.086a2 2 0 0 0-2.828 0L6 21',
  },
  package: {
    d: 'M11 21.73a2 2 0 0 0 2 0l7-4A2 2 0 0 0 21 16V8a2 2 0 0 0-1-1.73l-7-4a2 2 0 0 0-2 0l-7 4A2 2 0 0 0 3 8v8a2 2 0 0 0 1 1.73zM12 22V12M3.3 7l8.7 5 8.7-5M7.5 4.27l9 5.15',
  },
  'chevrons-up-down': { d: 'M7 15l5 5 5-5M7 9l5-5 5 5' },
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
  const { d, activeD }: IconSpec = ICONS[name]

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
      strokeWidth={strokeWidth ?? STROKE}
      strokeLinecap="round"
      strokeLinejoin="round"
      style={morph}
      aria-hidden="true"
    >
      <path d={d} style={tween} />
    </svg>
  )
}
