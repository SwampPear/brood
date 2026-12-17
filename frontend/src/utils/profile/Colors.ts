import type { Profile } from '@/types/Profile'

// The hues a profile can wear, the opals of the app's palette.
export const PROFILE_COLORS = ['#c084fc', '#818cf8', '#22d3ee', '#34d399', '#b39051', '#f472b6'] as const

// The first hue no profile wears, or the next in turn once all are worn.
export function unusedColor(profiles: Pick<Profile, 'color'>[]): string {
  const used = new Set(profiles.map((profile) => profile.color))
  return PROFILE_COLORS.find((color) => !used.has(color)) ?? PROFILE_COLORS[profiles.length % PROFILE_COLORS.length]
}
