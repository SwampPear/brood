import type { ReactNode } from 'react'

export function Hint({ children }: { children: ReactNode }) {
  return <p className="m-0 font-normal text-ink-faint">{children}</p>
}

// A field whose control a label cannot point at, a row of swatches or a list, named the way a field is.
export function Caption({ name, hint, children }: { name: string; hint?: string; children: ReactNode }) {
  return (
    <div className="flex flex-col gap-[0.3rem] font-semibold text-ink">
      {name}
      {hint && <Hint>{hint}</Hint>}
      {children}
    </div>
  )
}
