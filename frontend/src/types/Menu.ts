import type { IconName } from '@/components/icon/Icon'

interface MenuItem {
  id: string
  label: string
  icon?: IconName
}

export interface MenuBadge {
  text: string
  color: string
}

export interface MenuAction extends MenuItem {
  badge?: MenuBadge
  selected?: boolean // Present at all makes the section a radio group; true draws the check.
  onSelect: () => void
}

export interface MenuBranch extends MenuItem {
  sections: MenuSection[]
}

export type MenuEntry = MenuAction | MenuBranch

export interface MenuSection {
  actions: MenuEntry[]
}
