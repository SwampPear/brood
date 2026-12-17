import type { ReactNode } from 'react'

export const FIELD = 'flex flex-col gap-label text-fg-faint'

export function Field({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className={FIELD}>
      {label}
      {children}
    </div>
  )
}
