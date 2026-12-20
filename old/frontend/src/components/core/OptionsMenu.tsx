'use client'

import { ICON_BUTTON_ANCHOR } from '@/components/core/IconButton'
import { Menu } from '@/components/core/Menu'
import { Icon } from '@/components/icon/Icon'
import type { MenuSection } from '@/types/Menu'

// A menu opened by the `…` at the end of a row.
export function OptionsMenu({ label, sections }: { label: string; sections: MenuSection[] }) {
  return (
    <Menu label={label} sections={sections} align="end" anchorClass={`${ICON_BUTTON_ANCHOR} ml-auto`}>
      <Icon name="more" size={14} />
    </Menu>
  )
}
