'use client'

import { useState } from 'react'
import { messageOf } from '@/utils/core/Errors'
import { logError } from '@/utils/core/Log'

// Work that may be refused, whose refusal is shown where the person asked rather than lost.
export function useAttempt() {
  const [failure, setFailure] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)

  // Answers whether the work went through.
  async function attempt(work: () => Promise<unknown>) {
    setBusy(true)
    setFailure(null)
    try {
      await work()
      return true
    } catch (error) {
      setFailure(messageOf(error))
      logError(messageOf(error))
      return false
    } finally {
      setBusy(false)
    }
  }

  return { failure, busy, attempt, clear: () => setFailure(null) }
}
