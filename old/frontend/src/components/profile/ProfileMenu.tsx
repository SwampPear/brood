'use client'

import { Avatar } from '@/components/core/icon/Avatar'
import { Icon } from '@/components/core/icon/Icon'
import { Menu, type MenuBranch, type MenuSection } from '@/components/core/menu/Menu'
import { PANEL } from '@/components/core/surface/Panel'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { ROW_LAYOUT } from '@/components/core/surface/Row'
import type { Profile } from '@/types/Profile'
import { cx } from '@/utils/core/Cx'

const initialOf = (name: string) => name.trim().charAt(0).toUpperCase() || '?'

interface ProfileMenuProps {
  profile: Profile | null
  profiles: Profile[]
  onSelect: (name: string) => void
  onAdd: () => void
  onSettings: () => void
}

// Who you work as, in the corner of the top bar.
export function ProfileMenu({ profile, profiles, onSelect, onAdd, onSettings }: ProfileMenuProps) {
  const others = profiles.filter((one) => one.name !== profile?.name)
  const select: MenuBranch = {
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
      { actions: [{ id: 'new-profile', label: 'New Profile', icon: 'plus', onSelect: onAdd }] },
    ],
  }

  const sections: MenuSection[] = [{ actions: [select, { id: 'settings', label: 'Settings', icon: 'settings', onSelect: onSettings }] }]

  return (
    <div className={cx(ROW_LAYOUT, PANEL, 'h-row max-w-44 shrink-0 pr-[calc(0.4rem-3px)] text-sm')} role="group" aria-label="Profile">
      {profile ? <Avatar initials={initialOf(profile.name)} color={profile.color} size={16} /> : <Icon name="user" size={14} className="shrink-0" />}
      <span className="min-w-0 truncate">{profile?.name ?? 'No profile'}</span>
      <Menu label="Profiles" sections={sections} align="end" anchorLabel="Profiles" anchorClass={cx(ICON_BUTTON_ANCHOR, 'ml-auto')}>
        <Icon name="more" size={14} />
      </Menu>
    </div>
  )
}
