import type { ReactNode } from 'react'
import { cx } from '@/Cx'

const SHAPE =
  'group relative isolate w-fit self-start overflow-hidden rounded-sm border border-current/10 px-[0.55rem] py-[0.22rem] text-[0.8rem] transition-colors hover:border-current/20 focus-visible:outline-none'

const PLATE =
  'absolute inset-y-0 -left-1/4 w-[150%] [transform:translateX(-101%)_skewX(-18deg)] group-hover:animate-sweep group-focus-visible:animate-sweep motion-reduce:group-hover:animate-none motion-reduce:group-hover:[transform:skewX(-18deg)] motion-reduce:group-focus-visible:animate-none motion-reduce:group-focus-visible:[transform:skewX(-18deg)]'

// Three skewed plates, 90ms apart, cross the button on hover and stay. They sit behind the label: a negative z-index inside the button's own stacking context paints above its background and below its text.
function Sweep({ danger }: { danger: boolean }) {
  const plate = cx(PLATE, danger ? 'bg-danger/15' : 'bg-current/10')
  return (
    <span className="pointer-events-none absolute inset-0 -z-10 overflow-hidden group-disabled:hidden" aria-hidden>
      <i className={plate} />
      <i className={cx(plate, '[animation-delay:90ms]')} />
      <i className={cx(plate, '[animation-delay:180ms]')} />
    </span>
  )
}

interface ButtonProps {
  children: ReactNode
  onClick?: () => void
  danger?: boolean
  disabled?: boolean
  submit?: boolean
  form?: string
}

export function Button({ children, onClick, danger = false, disabled = false, submit = false, form }: ButtonProps) {
  return (
    <button
      type={submit || form ? 'submit' : 'button'}
      className={cx(SHAPE, 'cursor-pointer disabled:cursor-default disabled:opacity-50', danger && 'text-danger')}
      disabled={disabled}
      form={form}
      onClick={onClick}
    >
      <Sweep danger={danger} />
      {children}
    </button>
  )
}

export function LinkButton({ href, children }: { href: string; children: ReactNode }) {
  return (
    <a className={cx(SHAPE, 'no-underline')} href={href} target="_blank" rel="noreferrer">
      <Sweep danger={false} />
      {children}
    </a>
  )
}
