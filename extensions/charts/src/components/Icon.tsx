const ICONS = {
  plus: 'M12 5v14M5 12h14',
  'line-solid': 'M4 12h16',
  'line-dashed': 'M4 12h3M10.5 12h3M17 12h3',
  orthogonal: 'M4 18h8V6h8',
  straight: 'M4 18L20 6',
  curved: 'M4 18C12 18 12 6 20 6',
  'arrows-none': 'M4 12h16',
  'arrows-end': 'M4 12h16M15 7l5 5-5 5',
  'arrows-both': 'M4 12h16M15 7l5 5-5 5M9 7l-5 5 5 5',
}

export type IconName = keyof typeof ICONS

export function Icon({ name, size }: { name: IconName; size: number }) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill="none"
      stroke="currentColor"
      strokeWidth={1.75}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={ICONS[name]} />
    </svg>
  )
}
