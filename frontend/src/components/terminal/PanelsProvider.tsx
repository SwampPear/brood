'use client'

import type { ReactNode } from 'react'
import { PanelsContext, usePanelsState } from '@/hooks/terminal/usePanels'

export function PanelsProvider({ children }: { children: ReactNode }) {
  return <PanelsContext value={usePanelsState()}>{children}</PanelsContext>
}
