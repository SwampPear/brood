'use client'

import { useJson } from '@/hooks/core/useJson'
import type { RunningShell } from '@/types/Terminal'

// Every shell the daemon is running, and what each is doing.
export function useTerminals(): RunningShell[] {
  return useJson<RunningShell[]>('/api/terminals', ['terminals', 'resync']).data ?? []
}
