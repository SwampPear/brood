'use client'

import { useEffect, useRef, useState } from 'react'
import { writeStored } from '@/utils/Stored'

// The first render has no localStorage to read, so the stored value arrives after mount, and nothing is written until it has.
export function usePersistedState<Value>(key: string, initial: Value, parse: (stored: string | null) => Value) {
  const [value, setValue] = useState(initial)
  const hydrated = useRef(false)

  useEffect(() => {
    if (hydrated.current) writeStored(key, value)
  }, [value])

  useEffect(() => {
    setValue(parse(localStorage.getItem(key)))
    hydrated.current = true
  }, [])

  return [value, setValue] as const
}
