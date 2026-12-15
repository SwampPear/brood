'use client'

import { Avatar } from '@/components/profile/Avatar'
import { Container } from '@/components/core/Container'
import { ROW_LAYOUT } from '@/components/core/Row'
import { Icon } from '@/components/icon/Icon'
import { OptionsMenu } from '@/components/core/OptionsMenu'
import type { MenuSection } from '@/types/Menu'
import type { Profile } from '@/types/Profile'
import { initialOf } from '@/utils/core/Strings'

interface ProfileMenuProps {
  profile: Profile | null
  profiles: Profile[]
  onSelect: (name: string) => void
  onAdd: () => void
  onSettings: () => void
}

export function ProfileMenu({ profile, profiles, onSelect, onAdd, onSettings }: ProfileMenuProps) {
  const others = profiles.filter((one) => one.name !== profile?.name)
  const sections: MenuSection[] = [
    {
      actions: [
        {
          id: 'select-profile',
          label: 'Select Profile',
          icon: 'user',
          sections: [
            ...(others.length > 0
              ? [
                  {
                    actions: others.map((one) => ({
                      id: one.name,
                      label: one.name,
                      badge: { text: initialOf(one.name), color: one.color },
                      onSelect: () => onSelect(one.name),
                    })),
                  },
                ]
              : []),
            { actions: [{ id: 'new-profile', label: 'New Profile', icon: 'plus' as const, onSelect: onAdd }] },
          ],
        },
        { id: 'settings', label: 'Profile Settings', icon: 'settings', onSelect: onSettings },
      ],
    },
  ]

  return (
    <Container className={`${ROW_LAYOUT} h-row max-w-44 shrink-0`} role="group" aria-label="Profile">
      {profile ? <Avatar initials={initialOf(profile.name)} color={profile.color} size={16} /> : <Icon name="user" size={14} className="shrink-0" />}
      <span className="min-w-0 truncate">{profile?.name ?? 'No profile'}</span>
      <OptionsMenu label="Profiles" sections={sections} />
    </Container>
  )
}
