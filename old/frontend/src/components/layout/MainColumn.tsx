import type { ReactNode } from 'react'
import { TopBar } from './TopBar'

interface MainColumnProps {
  leading?: ReactNode
  trailing?: ReactNode
  children: ReactNode
}

export function MainColumn({ leading, trailing, children }: MainColumnProps) {
  return (
    <div className="flex min-w-0 flex-1 flex-col gap-gutter">
      <TopBar leading={leading} trailing={trailing} />
      {children}
    </div>
  )
}
