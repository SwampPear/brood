import type { MenuEntry, MenuSection } from '@/types/Menu'

// A run of entries, with the ones switched off by `false` left out.
export const section = (...actions: (MenuEntry | false)[]): MenuSection => ({ actions: actions.filter((action) => action !== false) })

// Sections in order, with the empty ones left out.
export const menuOf = (...sections: MenuSection[]): MenuSection[] => sections.filter((one) => one.actions.length > 0)
