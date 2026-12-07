import type { ReactNode } from 'react'
import { TopBar } from './TopBar'

export function MainColumn({ leading, children }: { leading?: ReactNode; children: ReactNode }) {
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-gutter">
      <TopBar leading={leading} />
      {children}
    </div>
  )
}
