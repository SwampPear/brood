'use client'

import * as Context from '@radix-ui/react-context-menu'
import { useRef, type ReactNode } from 'react'
import { MenuSections, SURFACE, type MenuAction, type MenuSection } from './Menu'

interface ContextMenuProps {
  label: string
  sections: MenuSection<MenuAction>[]
  children: ReactNode
}

export function ContextMenu({ label, sections, children }: ContextMenuProps) {
  // The primitive restores focus a timeout after closing, late enough to blur a row the selection just turned into a field, and blur ends such a field. Only a dismissal puts focus back.
  const selectedAnAction = useRef(false)
  const noting = sections.map((section) => ({
    ...section,
    actions: section.actions.map((action) => ({
      ...action,
      onSelect: () => {
        selectedAnAction.current = true
        action.onSelect()
      },
    })),
  }))
  return (
    <Context.Root>
      <Context.Trigger asChild>{children}</Context.Trigger>
      <Context.Portal>
        <Context.Content
          className={SURFACE}
          aria-label={label}
          collisionPadding={8}
          loop
          onCloseAutoFocus={(event) => {
            if (selectedAnAction.current) event.preventDefault()
            selectedAnAction.current = false
          }}
        >
          <MenuSections parts={Context} sections={noting} />
        </Context.Content>
      </Context.Portal>
    </Context.Root>
  )
}
