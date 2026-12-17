'use client'

import { useEffect, useRef } from 'react'

// One pending timer that a new start replaces and an unmount clears.
export function useTimeout() {
  const timer = useRef<ReturnType<typeof setTimeout> | null>(null)
  const stop = () => {
    if (timer.current) clearTimeout(timer.current)
    timer.current = null
  }
  const start = (run: () => void, delayMs: number) => {
    stop()
    timer.current = setTimeout(() => {
      timer.current = null
      run()
    }, delayMs)
  }
  useEffect(() => stop, [])
  return { start, stop }
}
