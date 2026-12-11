import { cx } from '@/utils/core/Cx'

interface AvatarProps {
  initials: string
  color: string
  size?: number
  className?: string
}

export function Avatar({ initials, color, size = 16, className }: AvatarProps) {
  return (
    <span
      className={cx('inline-flex shrink-0 items-center justify-center rounded-full leading-none font-bold text-ink select-none', className)}
      style={{ width: size, height: size, background: color, fontSize: Math.round(size * 0.55) }}
      aria-hidden
    >
      {initials}
    </span>
  )
}
