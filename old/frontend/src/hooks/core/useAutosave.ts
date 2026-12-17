'use client'

import { useEffect, useRef } from 'react'

const SAVE_AFTER_MS = 600

// Saves a pause after the last change, and at once when the page goes while a save still waits. waitingKey names what waits to be saved, so a new change starts the pause again, and is null when nothing does.
export function useAutosave(waitingKey: string | null, save: () => void) {
  // The save of the latest render, since what waits may be saved under a name it took since.
  const latestSave = useRef(save)
  const waiting = useRef<(() => void) | null>(null)

  useEffect(() => {
    latestSave.current = save
  })

  useEffect(() => {
    waiting.current = null
    if (waitingKey === null) return
    waiting.current = () => {
      waiting.current = null
      latestSave.current()
    }
    const timer = setTimeout(() => waiting.current?.(), SAVE_AFTER_MS)
    return () => clearTimeout(timer)
  }, [waitingKey])

  useEffect(() => () => waiting.current?.(), [])

  return {
    cancel: () => {
      waiting.current = null
    },
  }
}
