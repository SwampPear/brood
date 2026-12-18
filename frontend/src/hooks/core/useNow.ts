'use client'

import { useEffect, useState } from 'react'

// The time, read again every `everyMs` while `ticking`, so what is drawn against it moves.
export function useNow(everyMs: number, ticking = true) {
  const [now, setNow] = useState(() => Date.now())

  useEffect(() => {
    if (!ticking) return
    setNow(Date.now())
    const every = setInterval(() => setNow(Date.now()), everyMs)
    return () => clearInterval(every)
  }, [everyMs, ticking])

  return now
}
