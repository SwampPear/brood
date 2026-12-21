'use client'

import { useState } from 'react'

// The rows of a tree the person has opened.
export function useToggled() {
  const [toggled, setToggled] = useState<ReadonlySet<string>>(() => new Set())
  return {
    toggled,
    toggle: (key: string) =>
      setToggled((previous) => {
        const next = new Set(previous)
        if (!next.delete(key)) next.add(key)
        return next
      }),
    // A folder renamed stays as open as it was, and so do those in it.
    moved: (from: string, to: string) =>
      setToggled(
        (previous) => new Set([...previous].map((key) => (key === from || key.startsWith(`${from}/`) ? `${to}${key.slice(from.length)}` : key))),
      ),
  }
}
