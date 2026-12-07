'use client'

import * as Dialog from '@radix-ui/react-dialog'
import { useId, type ReactNode } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { PANEL } from '@/components/core/surface/Panel'
import { ROW_LAYOUT } from '@/components/core/surface/Row'
import { cx } from '@/utils/Cx'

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
        <Dialog.Overlay className="fixed inset-0 z-40 bg-ink/20 data-[state=open]:animate-fade-in" />
        <Dialog.Content
          className={cx(
            PANEL,
            'fixed top-1/2 left-1/2 z-50 flex max-h-[85vh] max-w-[calc(100vw-2rem)] -translate-1/2 flex-col gap-inset p-inset text-xs text-ink shadow-lg shadow-ink/10 outline-none data-[state=open]:animate-menu-in',
            WIDTH[size],
          )}
          aria-describedby={description ? said : undefined}
          onEscapeKeyDown={stay}
          onPointerDownOutside={stay}
          onInteractOutside={stay}
        >
          <header className={cx(ROW_LAYOUT, 'pr-[calc(0.4rem-3px)]')}>
            <Dialog.Title className="m-0 truncate text-sm font-semibold">{title}</Dialog.Title>
            {onClose && (
              <Dialog.Close
                className="ml-auto grid size-5 shrink-0 cursor-default place-items-center rounded-sm text-ink/30 hover:bg-ink/6 hover:text-ink/60"
                aria-label="Close"
              >
                <Icon name="close" size={12} />
              </Dialog.Close>
            )}
          </header>
          {description && (
            <Dialog.Description className="m-0 px-[0.4rem] text-ink-faint" id={said}>
              {description}
            </Dialog.Description>
          )}
          <div className="min-h-0 overflow-y-auto px-[0.4rem] py-[0.3rem]">{children}</div>
          {footer && <div className="flex justify-end gap-inset px-[0.4rem] pb-[0.3rem]">{footer}</div>}
        </Dialog.Content>
      </Dialog.Portal>
    </Dialog.Root>
  )
}
