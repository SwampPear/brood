'use client'

import { useState } from 'react'
import { Container } from '@/components/core/Container'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { Icon } from '@/components/icon/Icon'
import { useLog } from '@/hooks/core/useLog'
import { clearLog } from '@/utils/core/Log'

// A row under the panes, like the tab bar above them: the latest error in a container of its own, which opens upward to list the rest, newest first.
export function LogBar() {
  const entries = useLog()
  const [open, setOpen] = useState(false)
  const latest = entries.at(-1)
  return (
    <Container bg={false} className="relative flex h-row shrink-0 items-center gap-gutter overflow-visible">
      {open && entries.length > 0 && (
        <Container
          className="absolute inset-x-0 bottom-full mb-gutter max-h-48 overflow-y-auto p-inset text-xs text-danger"
          role="log"
          aria-label="Log history"
        >
          {[...entries].reverse().map((entry) => (
            <p key={entry.at + entry.message} className="m-0 py-[0.15rem]">
              {entry.message}
            </p>
          ))}
        </Container>
      )}
      <Container className="flex h-full min-w-0 flex-1 items-center gap-gutter pr-[0.15rem] pl-pad text-xs" aria-label="Log">
        <button
          type="button"
          className="min-w-0 flex-1 cursor-default truncate text-left text-danger disabled:text-fg/30"
          disabled={!latest}
          aria-expanded={open}
          onClick={() => setOpen(!open)}
        >
          {latest?.message ?? 'All good here!'}
        </button>
        {latest && (
          <button type="button" aria-label="Clear log" className={ICON_BUTTON} onClick={() => (clearLog(), setOpen(false))}>
            <Icon name="close" size={12} />
          </button>
        )}
      </Container>
    </Container>
  )
}
