import type { ReactNode } from 'react'
import { cx } from '@/utils/Cx'

export function Panel({ children }: { children: ReactNode }) {
  return <div className="flex flex-col gap-5 [&>button]:self-start">{children}</div>
}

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

export function Group({ legend, danger = false, children }: { legend: string; danger?: boolean; children: ReactNode }) {
  return (
    <fieldset
      className={cx(
        'm-0 flex flex-col items-start gap-[0.6rem] rounded-sm border px-[0.8rem] pt-[0.5rem] pb-[0.8rem]',
        danger ? 'border-danger/35 bg-danger/5' : 'border-ink/10',
      )}
    >
      <legend className={cx('px-1 font-semibold', danger ? 'text-danger' : 'text-ink-faint')}>{legend}</legend>
      {children}
    </fieldset>
  )
}

export function Failure({ refusal }: { refusal: string | null }) {
  return (
    refusal && (
      <p className="m-0 text-danger" role="alert">
        {refusal}
      </p>
    )
  )
}
