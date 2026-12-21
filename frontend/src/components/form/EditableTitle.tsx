'use client'

import { useRef, useState } from 'react'
import { useAttempt } from '@/hooks/core/useAttempt'
import { Failure } from './Failure'

interface EditableTitleProps {
  value: string
  label: string
  onRename: (name: string) => Promise<unknown>
}

// A heading that is its own field: Enter or leaving it renames, and Escape puts the title back. A name refused stays, to be mended.
export function EditableTitle({ value, label, onRename }: EditableTitleProps) {
  const [draft, setDraft] = useState(value)
  const rename = useAttempt()
  const cancelled = useRef(false)

  function submit() {
    const name = draft.trim()
    if (cancelled.current || name === '' || name === value) {
      cancelled.current = false
      rename.clear()
      setDraft(value)
    } else void rename.attempt(() => onRename(name))
  }

  return (
    <div className="flex min-w-0 flex-col gap-label">
      <h1 className="-mx-1 my-0 text-base font-semibold">
        <input
          className="max-w-96 rounded-sm bg-transparent px-1 text-fg outline-none field-sizing-content hover:bg-fg/6 focus:bg-fg/9 aria-invalid:ring-1 aria-invalid:ring-danger"
          aria-label={label}
          aria-invalid={rename.failure !== null || undefined}
          spellCheck={false}
          value={draft}
          onChange={(event) => {
            rename.clear()
            setDraft(event.target.value)
          }}
          onKeyDown={(event) => {
            if (event.key !== 'Enter' && event.key !== 'Escape') return
            cancelled.current = event.key === 'Escape'
            event.currentTarget.blur()
          }}
          onBlur={submit}
        />
      </h1>
      <Failure message={rename.failure} />
    </div>
  )
}
