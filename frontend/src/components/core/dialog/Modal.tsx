'use client'

import * as Dialog from '@radix-ui/react-dialog'
import { useId, type ReactNode } from 'react'
import { cx } from '@/utils/Cx'
import { Icon } from './Icon'

const WIDTH = { small: 'w-96', medium: 'w-[32rem]', large: 'w-[44rem]' }

interface ModalProps {
  title: string
  description?: string
  size?: keyof typeof WIDTH
  // Leaving it out makes the modal one that must be answered: no close button, no escape, no click-away.
  onClose?: () => void
  footer?: ReactNode
  children: ReactNode
}

export function Modal({ title, description, size = 'medium', onClose, footer, children }: ModalProps) {
  const said = useId()
  const stay = (event: Event) => !onClose && event.preventDefault()

  return (
    <Dialog.Root open onOpenChange={(next) => !next && onClose?.()}>
      <Dialog.Portal>
        <Dialog.Overlay className="fixed inset-0 z-40 bg-ink/20 data-[state=open]:animate-menu-in" />
        <Dialog.Content
          className={cx(
            'fixed top-1/2 left-1/2 z-50 flex max-h-[85vh] max-w-[calc(100vw-2rem)] -translate-1/2 flex-col rounded-sm border border-ink/10 bg-sand-50 text-sm text-ink shadow-xl shadow-ink/10 outline-none data-[state=open]:animate-menu-in',
            WIDTH[size],
          )}
          aria-describedby={description ? said : undefined}
          onEscapeKeyDown={stay}
          onPointerDownOutside={stay}
          onInteractOutside={stay}
        >
          <header className="flex items-center gap-2 px-5 pt-4">
            <Dialog.Title className="m-0 font-display text-base tracking-tight">{title}</Dialog.Title>
            {onClose && (
              <Dialog.Close className="ml-auto flex cursor-pointer rounded-sm p-1 text-ink/45 hover:bg-ink/6 hover:text-ink" aria-label="Close">
                <Icon name="close" size={14} />
              </Dialog.Close>
            )}
          </header>
          {description && (
            <Dialog.Description className="m-0 px-5 pt-1 text-ink-faint" id={said}>
              {description}
            </Dialog.Description>
          )}
          <div className="min-h-0 overflow-y-auto px-5 py-4">{children}</div>
          {footer && <div className="flex justify-end gap-2 border-t border-ink/10 px-5 py-3">{footer}</div>}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
