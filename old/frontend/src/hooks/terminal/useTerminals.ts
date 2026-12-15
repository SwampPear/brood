'use client'

import { createContext, useContext } from 'react'
import type { useTerminalsState } from './useTerminalsState'

export type Terminals = ReturnType<typeof useTerminalsState>

export const TerminalsContext = createContext<Terminals | null>(null)

export function useTerminals(): Terminals {
  const terminals = useContext(TerminalsContext)
  if (!terminals) throw new Error('useTerminals needs a TerminalsProvider above it')
  return terminals
}
