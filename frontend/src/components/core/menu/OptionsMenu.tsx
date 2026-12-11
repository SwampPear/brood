'use client'

import { Icon } from '@/components/core/icon/Icon'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { cx } from '@/utils/core/Cx'
import { Menu, type MenuSection } from './Menu'

// The ⋮ at the end of a row, holding what can be done to the thing the row names.
export function OptionsMenu({ label, sections }: { label: string; sections: MenuSection[] }) {
  return (
    <Menu label={label} anchorLabel={`Options for ${label}`} anchorClass={cx(ICON_BUTTON_ANCHOR, 'ml-0!')} align="end" sections={sections}>
      <Icon name="ellipsis-vertical" size={14} />
    </Menu>
  )
}
