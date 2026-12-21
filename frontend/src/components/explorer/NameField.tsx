'use client'

import { useEffect, useRef, useState } from 'react'
import { useAttempt } from '@/hooks/core/useAttempt'
import { stemOf } from '@/utils/file/Files'

interface NameFieldProps {
  value: string
  label: string
  onRename: (name: string) => Promise<unknown>
  onDone: () => void // Once it is renamed, or left as it was.
}

// A row's name as it is typed, over the row's own. Enter or leaving it renames, and Escape leaves it as it was. A name refused stays, to be mended, until it is left.
export function NameField({ value, label, onRename, onDone }: NameFieldProps) {
  const [draft, setDraft] = useState(value)
  const rename = useAttempt()
  const input = useRef<HTMLInputElement>(null)
  const ended = useRef(false)

  // The name is selected without its extension, so typing keeps that.
  useEffect(() => {
    input.current?.focus()
    input.current?.setSelectionRange(0, stemOf(value).length)
  }, [value])

  const end = () => {
    if (ended.current) return
    ended.current = true
    onDone()
  }

  const submit = async () => {
    if (ended.current || rename.busy) return
    const name = draft.trim()
    if (name === '' || name === value || (await rename.attempt(() => onRename(name)))) end()
  }

  return (
    <span className="flex min-w-0 flex-1 flex-col">
      <input
        ref={input}
        className="w-full min-w-0 rounded-sm bg-fg/9 px-1 text-fg outline-none ring-1 ring-accent aria-invalid:ring-danger"
        aria-label={label}
        aria-invalid={rename.failure !== null || undefined}
        spellCheck={false}
        readOnly={rename.busy}
        value={draft}
        onChange={(event) => {
          rename.clear()
          setDraft(event.target.value)
        }}
        onClick={(event) => event.stopPropagation()}
        onDoubleClick={(event) => event.stopPropagation()}
        onContextMenu={(event) => event.stopPropagation()}
        onKeyDown={(event) => {
          event.stopPropagation()
          if (event.nativeEvent.isComposing) return
          if (event.key === 'Enter') void submit()
          else if (event.key === 'Escape') end()
        }}
        onBlur={() => (rename.failure === null ? void submit() : end())}
      />
      {rename.failure !== null && (
        <span className="text-xs whitespace-normal text-danger" role="alert">
          {rename.failure}
        </span>
      )}
    </span>
  )
}
