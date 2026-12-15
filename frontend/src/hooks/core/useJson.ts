'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import type { DaemonEvent } from '@/types/Event'
import { getJson } from '@/utils/core/Api'
import { messageOf } from '@/utils/core/Errors'
import { onDaemonEvent } from '@/utils/core/Events'

// Reads a path of the daemon on mount, and again whenever it says one of `reloadOn` happened. Reads are numbered, so a slow answer that lands after a newer one is dropped.
export function useJson<Answer>(path: string, reloadOn: readonly DaemonEvent['type'][]) {
  const [data, setData] = useState<Answer | null>(null)
  const [error, setError] = useState<string | null>(null)
  const reads = useRef(0)

  const reload = useCallback(async () => {
    const read = ++reads.current
    try {
      const answer = await getJson<Answer>(path)
      if (read !== reads.current) return
      setData(answer)
      setError(null)
    } catch (failure) {
      if (read !== reads.current) return
      setData(null) // What was read before is no longer what is there.
      setError(messageOf(failure))
    }
  }, [path])

  useEffect(() => {
    void reload()
  }, [reload])

  const kinds = reloadOn.join()
  useEffect(() => onDaemonEvent((event) => kinds.split(',').includes(event.type) && void reload()), [kinds, reload])

  return { data, error, reload }
}
