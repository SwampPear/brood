'use client'

import { useEffect, useState } from 'react'
import { writeStored } from '@/utils/core/Stored'

// The first render has no localStorage to read, so the stored value arrives after mount, and nothing is written until it has. Whether it has is state rather than a ref, since Strict Mode runs the effects twice and a ref set by the first run would let the second write the initial value over the store.
export function usePersistedState<Value>(key: string, initial: Value, parse: (stored: string | null) => Value) {
  const [value, setValue] = useState(initial)
  const [hydrated, setHydrated] = useState(false)

  useEffect(() => {
    if (hydrated) writeStored(key, value)
  }, [key, value, hydrated])

  useEffect(() => {
    setValue(parse(localStorage.getItem(key)))
    setHydrated(true)
  }, [])

  return [value, setValue, hydrated] as const
}
