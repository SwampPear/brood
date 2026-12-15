'use client'

import { Avatar } from '@/components/profile/Avatar'
import { Container } from '@/components/core/Container'
import { Icon } from '@/components/core/Icon'
import { Menu } from '@/components/core/Menu'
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
        { id: 'settings', label: 'Settings', icon: 'settings', onSelect: onSettings },
      ],
    },
  ]

  return (
    <Container
      className="flex h-row max-w-44 shrink-0 items-center gap-[0.35rem] px-[0.4rem] text-sm font-semibold text-fg/78"
      role="group"
      aria-label="Profile"
    >
      {profile ? <Avatar initials={initialOf(profile.name)} color={profile.color} size={16} /> : <Icon name="user" size={14} className="shrink-0" />}
      <span className="min-w-0 truncate">{profile?.name ?? 'No profile'}</span>
      <Menu
        label="Profiles"
        sections={sections}
        align="end"
        anchorClass="ml-auto grid size-5 shrink-0 cursor-default place-items-center rounded-sm text-fg/30 hover:bg-fg/6 hover:text-fg/60 data-[state=open]:bg-fg/6 data-[state=open]:text-fg/60"
      >
        <Icon name="more" size={14} />
      </Menu>
    </Container>
  )
}
