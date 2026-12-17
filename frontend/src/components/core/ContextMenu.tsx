'use client'

import * as Context from '@radix-ui/react-context-menu'
import type { ReactNode } from 'react'
import { MenuSections, SURFACE } from '@/components/core/Menu'
import type { MenuSection } from '@/types/Menu'

interface ContextMenuProps {
  label: string
  sections: MenuSection[]
  children: ReactNode // What the menu opens on, on a right click.
}

// A menu opened on its children by a right click, in the dropdown's look. With nothing in it, the right click is left to the browser.
export function ContextMenu({ label, sections, children }: ContextMenuProps) {
  if (sections.length === 0) return children
  return (
    <Context.Root>
      <Context.Trigger asChild>{children}</Context.Trigger>
      <Context.Portal>
        <Context.Content className={SURFACE} aria-label={label} collisionPadding={8} loop>
          <MenuSections kit={Context} sections={sections} />
        </Context.Content>
      </Context.Portal>
    </Context.Root>
  )
}
