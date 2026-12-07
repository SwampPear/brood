import type { ReactNode } from 'react'
import { ProfileSwitcher } from '@/components/profile/ProfileSwitcher'

export function TopBar({ leading }: { leading?: ReactNode }) {
  return (
    <header className="flex h-[calc(var(--spacing-row)+2*var(--spacing-inset))] shrink-0 items-start justify-between p-inset">
      <div className="flex">{leading}</div>
      <ProfileSwitcher />
    </header>
  )
}
