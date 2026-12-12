import type { ReactNode } from 'react'

export function FormColumn({ children }: { children: ReactNode }) {
  return <div className="flex flex-col gap-5 [&>button]:self-start">{children}</div>
}
