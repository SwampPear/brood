'use client'

import type { ReactNode } from 'react'
import { Button } from '@/components/core/form/Button'
import { Modal } from './Modal'

interface ConfirmProps {
  title: string
  description: string
  confirmLabel: string
  onConfirm: () => void
  onClose: () => void
  children: ReactNode
}

export function Confirm({ title, description, confirmLabel, onConfirm, onClose, children }: ConfirmProps) {
  return (
    <Modal
      title={title}
      description={description}
      size="small"
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button
            danger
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
      <p className="m-0 text-ink-soft">{children}</p>
    </Modal>
  )
}
