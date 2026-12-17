'use client'

import type { ReactNode } from 'react'
import { Button } from '@/components/core/form/Button'
import { Modal } from './Modal'

interface ConfirmProps {
  title: string
  description?: string
  confirmLabel: string
  onConfirm: () => void
  onClose: () => void
  confirmDisabled?: boolean
  field?: ReactNode
  children?: ReactNode
}

export function Confirm({ title, description, confirmLabel, onConfirm, onClose, confirmDisabled, field, children }: ConfirmProps) {
  return (
    <Modal
      title={title}
      description={description}
      size="small"
      onClose={onClose}
      footer={
        <>
          <Button
            danger
            disabled={confirmDisabled}
            onClick={() => {
              onConfirm()
              onClose()
            }}
          >
            {confirmLabel}
          </Button>
        </>
      }
    >
      {children && <p className="m-0 text-ink-soft">{children}</p>}
      {field && <div className="mt-2">{field}</div>}
    </Modal>
  )
}
