'use client'

import { useCallback, useEffect, useRef, useState } from 'react'
import { getJson } from '@/utils/core/Api'

// Reads a path of the daemon on mount and again on `reload`. Reads are numbered, so a slow answer that lands after a newer one is dropped.
export function useJson<Answer>(path: string) {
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
      if (read === reads.current) setError(failure instanceof Error ? failure.message : String(failure))
    }
  }, [path])

  useEffect(() => {
    void reload()
  }, [reload])

  return { data, error, reload }
}
