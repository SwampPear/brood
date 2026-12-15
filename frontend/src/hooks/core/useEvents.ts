'use client'

import { useEffect, useRef } from 'react'
import type { DaemonEvent } from '@/types/Event'
import { apiUrl } from '@/utils/core/Api'

// Follows what the daemon says changed, for as long as the caller is on screen. A connection that was lost and came back may have missed events, so it says `resync` when it does.
export function useEvents(onEvent: (event: DaemonEvent) => void) {
  const latest = useRef(onEvent)
  useEffect(() => {
    latest.current = onEvent
  })

  useEffect(() => {
    const source = new EventSource(apiUrl('/api/events'))
    let opened = false
    source.onopen = () => {
      if (opened) latest.current({ type: 'resync' })
      opened = true
    }
    source.onmessage = (message) => latest.current(JSON.parse(message.data))
    return () => source.close()
  }, [])
}
