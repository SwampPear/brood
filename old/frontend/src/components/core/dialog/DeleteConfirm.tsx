'use client'

import { useState, type ComponentProps } from 'react'
import { NameField } from '@/components/core/form/NameField'
import { Confirm } from './Confirm'

interface DeleteConfirmProps extends Omit<ComponentProps<typeof Confirm>, 'confirmDisabled' | 'field' | 'children'> {
  phraseToType: string
}

export function DeleteConfirm({ phraseToType, onConfirm, onClose, ...confirm }: DeleteConfirmProps) {
  const [typed, setTyped] = useState('')
  const matches = typed === phraseToType
  return (
    <Confirm
      {...confirm}
      onConfirm={onConfirm}
      onClose={onClose}
      confirmDisabled={!matches}
      children={
        <>
          Type <span className="font-mono text-ink">{phraseToType}</span> to confirm.
        </>
      }
      field={
        <form
          onSubmit={(event) => {
            event.preventDefault()
            if (!matches) return
            onConfirm()
            onClose()
          }}
        >
          <NameField
            value={typed}
            onChange={setTyped}
            refusal={null}
            placeholder={phraseToType}
            label={`Type ${phraseToType} to confirm`}
            labelHidden
            mono
          />
        </form>
      }
    />
  )
}
