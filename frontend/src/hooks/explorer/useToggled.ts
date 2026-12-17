'use client'

import { useState } from 'react'

// The rows of a tree the person has turned from how they start.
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
  }
}
