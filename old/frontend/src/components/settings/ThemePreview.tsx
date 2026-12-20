import type { Theme } from '@/types/Theme'

// A theme shown as a small window drawn in it, since what is chosen between is how the app looks rather than a list of hexes.
export function ThemePreview({ theme }: { theme: Theme }) {
  const { colors } = theme
  return (
    <span
      aria-hidden
      className="flex h-7 w-11 shrink-0 overflow-hidden rounded-sm border"
      style={{ background: colors.surface, borderColor: colors.border }}
    >
      <span className="w-1/3" style={{ background: colors['surface-raised'] }} />
      <span className="flex flex-1 flex-col justify-center gap-[3px] px-[4px]">
        <span className="h-[3px] rounded-full" style={{ background: colors.fg }} />
        <span className="h-[3px] w-2/3 rounded-full" style={{ background: colors['fg-faint'] }} />
        <span className="h-[3px] w-1/3 rounded-full" style={{ background: colors.accent }} />
      </span>
    </span>
  )
}
