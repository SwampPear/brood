'use client'

import { useEffect, useRef, useState, type RefObject } from 'react'
import type { TreeEntry } from '@/types/Doc'
import type { Refusal } from '@/types/Refusal'
import { displayName } from './Files'

interface RenameRowProps {
  entry: Pick<TreeEntry, 'kind' | 'name'>
  onDone: (name: string | null) => Refusal
  // Where focus goes once the name is settled from the keyboard; the input it was in is about to unmount.
  returnFocusTo: RefObject<HTMLElement | null>
}

// Editable as far as the name is shown: a note hands back the extension its tag stood in for.
export function RenameRow({ entry, onDone, returnFocusTo }: RenameRowProps) {
  const shown = entry.kind === 'file' ? displayName(entry.name) : entry.name
  const extension = entry.name.slice(shown.length)
  const [value, setValue] = useState(shown)
  const [refusal, setRefusal] = useState<Refusal>(null)
  const input = useRef<HTMLInputElement>(null)
  // Enter commits then blurs, and the blur must not commit again; Escape must not be undone.
  const settled = useRef(false)

  useEffect(() => {
    input.current?.focus()
    input.current?.select()
    input.current?.scrollIntoView({ block: 'nearest' })
  }, [])

  function commitFromKeyboard(name: string | null) {
    if (settled.current) return
    const refused = onDone(name)
    if (refused) return setRefusal(refused)
    settled.current = true
    returnFocusTo.current?.focus()
  }

  // Leaving a name that was refused abandons it rather than keeping a field open nobody is looking at.
  function commitFromBlur(name: string | null) {
    if (settled.current) return
    settled.current = true
    if (onDone(name)) onDone(null)
  }

  const typed = () => (value.trim() ? `${value.trim()}${extension}` : null)

  return (
    <input
      ref={input}
      className="min-w-0 flex-1 rounded-sm border border-transparent bg-transparent p-0 text-ink outline-none selection:bg-(--tint)/40 focus:border-(--tint)/60 aria-invalid:border-danger"
      aria-label={`Rename ${entry.name}`}
      aria-invalid={refusal !== null}
      title={refusal ?? undefined}
      spellCheck={false}
      autoComplete="off"
      value={value}
      onChange={(event) => {
        setValue(event.target.value)
        setRefusal(null)
      }}
      onClick={(event) => event.stopPropagation()}
      onBlur={() => commitFromBlur(typed())}
      onKeyDown={(event) => {
        event.stopPropagation()
        if (event.key === 'Enter') commitFromKeyboard(typed())
        else if (event.key === 'Escape') commitFromKeyboard(null)
      }}
    />
  )
}
