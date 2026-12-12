'use client'

import { useRef, useState } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import type { Refusal } from '@/types/Refusal'
import { messageOf } from '@/utils/core/Errors'
import { Failure } from './Failure'

interface EditableTitleProps {
  value: string
  // What the title names, such as Agent, for the pencil's label and the field's.
  label: string
  onRename: (name: string) => Promise<Refusal>
}

// A heading that is its own field, with a pencil to its right on hover: Enter or leaving it renames, and Escape puts the title back.
export function EditableTitle({ value, label, onRename }: EditableTitleProps) {
  const [text, setText] = useState(value)
  const [shown, setShown] = useState(value)
  const [refusal, setRefusal] = useState<Refusal>(null)
  const field = useRef<HTMLInputElement>(null)
  const cancelled = useRef(false)

  if (shown !== value) {
    setShown(value)
    setText(value)
  }

  const putBack = () => {
    setText(value)
    setRefusal(null)
  }

  const submit = async (name: string) => {
    const wanted = name.trim()
    if (cancelled.current || wanted === '' || wanted === value) return putBack()
    try {
      setRefusal(await onRename(wanted))
    } catch (error) {
      setRefusal(messageOf(error))
    }
  }

  return (
    <div className="flex flex-col gap-2">
      <h1 className="group m-0 flex w-fit items-center gap-1 text-base font-semibold">
        <input
          ref={field}
          className="m-0 rounded-sm bg-transparent px-1 -mx-1 text-ink outline-none field-sizing-content hover:bg-ink/6 focus:bg-ink/9 aria-invalid:ring-1 aria-invalid:ring-danger"
          aria-label={`${label} name`}
          aria-invalid={refusal ? true : undefined}
          spellCheck={false}
          value={text}
          onFocus={() => {
            cancelled.current = false
          }}
          onChange={(event) => {
            setText(event.target.value)
            setRefusal(null)
          }}
          onKeyDown={(event) => {
            if (event.key === 'Enter') {
              event.preventDefault()
              event.currentTarget.blur()
            }
            if (event.key === 'Escape') {
              cancelled.current = true
              event.currentTarget.blur()
            }
          }}
          onBlur={(event) => void submit(event.currentTarget.value)}
        />
        <button
          type="button"
          tabIndex={-1}
          className="grid size-5 shrink-0 cursor-default place-items-center text-ink/30 opacity-0 group-hover:opacity-100 group-focus-within:opacity-0"
          aria-label={`Rename ${label}`}
          onClick={() => field.current?.select()}
        >
          <Icon name="pencil" size={13} />
        </button>
      </h1>
      <Failure message={refusal} />
    </div>
  )
}
