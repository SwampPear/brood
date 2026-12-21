import type { ReactNode } from 'react'

const SHAPE =
  'group relative isolate w-fit self-start overflow-hidden rounded-sm border border-current/10 px-[0.55rem] py-[0.22rem] text-[0.8rem] transition-colors hover:border-current/20 focus-visible:outline-none cursor-pointer disabled:cursor-default disabled:opacity-50'

const PLATE =
  'absolute inset-y-0 -left-1/4 w-[150%] bg-current/[0.03] [transform:translateX(-101%)_skewX(-18deg)] group-hover:animate-sweep group-focus-visible:animate-sweep motion-reduce:group-hover:animate-none motion-reduce:group-hover:[transform:skewX(-18deg)] motion-reduce:group-focus-visible:animate-none motion-reduce:group-focus-visible:[transform:skewX(-18deg)]'

// Three skewed plates, 90ms apart, cross the button on hover and stay. They sit behind the label: a negative z-index inside the button's own stacking context paints above its background and below its text.
function Sweep() {
  return (
    <span className="pointer-events-none absolute inset-0 -z-10 overflow-hidden group-disabled:hidden" aria-hidden>
      <i className={PLATE} />
      <i className={`${PLATE} [animation-delay:90ms]`} />
      <i className={`${PLATE} [animation-delay:180ms]`} />
    </span>
  )
}

interface ButtonProps {
  children: ReactNode
  onClick?: () => void
  disabled?: boolean
  form?: string // The form it submits.
  danger?: boolean // Written in the colour of what it cannot take back.
}

export function Button({ children, onClick, disabled = false, form, danger = false }: ButtonProps) {
  return (
    <button type={form ? 'submit' : 'button'} className={danger ? `${SHAPE} text-danger` : SHAPE} disabled={disabled} form={form} onClick={onClick}>
      <Sweep />
      {children}
    </button>
  )
}
