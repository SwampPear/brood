import { ProfileSwitcher } from '@/components/profile/ProfileSwitcher'

export function TopBar() {
  return (
    <header className="flex h-[calc(var(--spacing-row)+2*var(--spacing-inset))] shrink-0 items-start justify-end p-inset">
      <ProfileSwitcher />
    </header>
  )
}
