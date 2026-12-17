'use client'

import * as Dialog from '@radix-ui/react-dialog'
import type { ReactNode } from 'react'
import { Icon } from '@/components/icon/Icon'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { ROW_LAYOUT } from '@/components/core/Row'

interface ModalProps {
  title: string
  wide?: boolean // For a line too long to read in the usual width.
  onClose: () => void
  footer?: ReactNode
  children: ReactNode
}

export function Modal({ title, wide = false, onClose, footer, children }: ModalProps) {
  return (
    <Dialog.Root open onOpenChange={(next) => !next && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-black/40 data-[state=open]:animate-fade-in" />
        <Dialog.Content
          className={`${wide ? 'w-xl' : 'w-96'} fixed top-1/2 left-1/2 z-50 flex max-h-[85vh] max-w-[calc(100vw-2rem)] -translate-1/2 flex-col gap-inset rounded-sm border border-fg/10 bg-surface-raised p-inset text-xs text-fg shadow-lg shadow-black/30 outline-none data-[state=open]:animate-menu-in`}
          aria-describedby={undefined}
        >
          <header className={`${ROW_LAYOUT} pr-pad-icon`}>
            <Dialog.Title className="m-0 truncate text-sm font-semibold">{title}</Dialog.Title>
            <Dialog.Close className={`${ICON_BUTTON} ml-auto`} aria-label="Close">
              <Icon name="close" size={12} />
            </Dialog.Close>
          </header>
          <div className="min-h-0 overflow-y-auto px-pad py-label">{children}</div>
          {footer && <div className="flex justify-center gap-inset px-pad pb-label">{footer}</div>}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
