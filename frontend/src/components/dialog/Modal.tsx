'use client'

import * as Dialog from '@radix-ui/react-dialog'
import type { ReactNode } from 'react'
import { Icon } from '@/components/icon/Icon'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { ROW_LAYOUT } from '@/components/core/Row'

interface ModalProps {
  title: string
  onClose: () => void
  footer?: ReactNode
  children: ReactNode
}

export function Modal({ title, onClose, footer, children }: ModalProps) {
  return (
    <Dialog.Root open onOpenChange={(next) => !next && onClose()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-black/40 data-[state=open]:animate-fade-in" />
        <Dialog.Content
          className="fixed top-1/2 left-1/2 z-50 flex max-h-[85vh] w-96 max-w-[calc(100vw-2rem)] -translate-1/2 flex-col gap-inset rounded-sm border border-fg/10 bg-surface-raised p-inset text-xs text-fg shadow-lg shadow-black/30 outline-none data-[state=open]:animate-menu-in"
          aria-describedby={undefined}
        >
          <header className={`${ROW_LAYOUT} pr-[calc(0.4rem-3px)]`}>
            <Dialog.Title className="m-0 truncate text-sm font-semibold">{title}</Dialog.Title>
            <Dialog.Close className={`${ICON_BUTTON} ml-auto`} aria-label="Close">
              <Icon name="close" size={12} />
            </Dialog.Close>
          </header>
          <div className="min-h-0 overflow-y-auto px-[0.4rem] py-[0.3rem]">{children}</div>
          {footer && <div className="flex justify-center gap-inset px-[0.4rem] pb-[0.3rem]">{footer}</div>}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
