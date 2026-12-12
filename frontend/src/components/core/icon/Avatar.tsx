interface AvatarProps {
  initials: string
  color: string
  size?: number
}

export function Avatar({ initials, color, size = 16 }: AvatarProps) {
  return (
    <span
      className="inline-flex shrink-0 items-center justify-center rounded-full leading-none font-bold text-ink select-none"
      style={{ width: size, height: size, background: color, fontSize: Math.round(size * 0.55) }}
      aria-hidden
    >
      {initials}
    </span>
  )
}
