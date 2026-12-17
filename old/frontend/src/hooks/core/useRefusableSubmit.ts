'use client'

import { useState, type FormEvent } from 'react'
import type { Refusal } from '@/types/Refusal'
import { messageOf } from '@/utils/core/Errors'

// Work that answers with the server's refusal or null; a failure that is not a refusal is shown the same way rather than lost.
export function useRefusableSubmit(onDone?: () => void) {
  const [refusal, setRefusal] = useState<Refusal>(null)
  const [busy, setBusy] = useState(false)

  async function run(work: () => Promise<Refusal>) {
    setBusy(true)
    try {
      const refused = await work()
      if (refused) return setRefusal(refused)
      onDone?.()
    } catch (error) {
      setRefusal(messageOf(error))
    } finally {
      setBusy(false)
    }
  }

  return {
    refusal,
    busy,
    refuse: setRefusal,
    run,
    onFormSubmit: (work: () => Promise<Refusal>) => (event: FormEvent) => {
      event.preventDefault()
      void run(work)
    },
    // Typing into a field takes back the refusal it was shown for.
    changing:
      <Value>(set: (value: Value) => void) =>
      (value: Value) => {
        set(value)
        setRefusal(null)
      },
  }
}
