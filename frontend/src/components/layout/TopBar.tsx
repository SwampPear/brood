import type { ReactNode } from 'react'
import { ProfileSwitcher } from '@/components/profile/ProfileSwitcher'

export function TopBar({ leading, trailing }: { leading?: ReactNode; trailing?: ReactNode }) {
  return (
    <header className="flex h-row shrink-0 items-center gap-gutter">
      <div className="flex min-w-0 flex-1 items-center">{leading}</div>
      <ProfileSwitcher />
      {trailing}
    </header>
  )
}
