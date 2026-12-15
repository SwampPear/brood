'use client'

import { ICON_BUTTON_ANCHOR } from '@/components/core/IconButton'
import { Menu } from '@/components/core/Menu'
import { Icon } from '@/components/icon/Icon'
import { useTabs } from '@/hooks/tabs/useTabs'
import { menuOf, section } from '@/utils/core/Menus'

// What a tab can open as that is not a file.
export function NewTabMenu() {
  const tabs = useTabs()
  if (tabs.project === null) return null
  const sections = menuOf(section({ id: 'terminal', label: 'Terminal', icon: 'terminal', onSelect: () => tabs.openTerminal() }))
  return (
    <Menu label="New tab" sections={sections} anchorClass={`${ICON_BUTTON_ANCHOR} size-row`}>
      <Icon name="plus" size={14} />
    </Menu>
  )
}
