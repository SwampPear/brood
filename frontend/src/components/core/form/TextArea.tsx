import { useId, type ReactNode } from 'react'
import type { Refusal } from '@/types/Refusal'
import { cx } from '@/utils/core/Cx'
import { Failure } from './Failure'

interface TextAreaProps {
  label: string
  labelHidden?: boolean
  value: string
  onChange: (value: string) => void
  placeholder: string
  refusal?: Refusal
  footer?: ReactNode
}

export function TextArea({ label, labelHidden = false, value, onChange, placeholder, refusal = null, footer }: TextAreaProps) {
  const id = useId()
  const text = (
    <textarea
      id={id}
      className={cx(
        'max-h-96 min-h-28 resize-none px-[0.4rem] py-[0.3rem] font-normal text-ink outline-none field-sizing-content placeholder:text-ink/30',
        footer ? 'bg-transparent' : 'rounded-sm bg-ink/6 focus:bg-ink/9 aria-invalid:ring-1 aria-invalid:ring-danger',
      )}
      value={value}
      onChange={(event) => onChange(event.target.value)}
      aria-invalid={refusal ? true : undefined}
      placeholder={placeholder}
    />
  )

  return (
    <div className="flex flex-col gap-2">
      <div className="flex flex-col gap-[0.3rem] text-ink-faint">
        <label htmlFor={id} className={labelHidden ? 'sr-only' : undefined}>
          {label}
        </label>
        {footer ? (
          <div className="flex flex-col rounded-sm bg-ink/6 focus-within:bg-ink/9 has-aria-invalid:ring-1 has-aria-invalid:ring-danger">
            {text}
            <div className="flex items-center gap-2 px-[0.4rem] pb-[0.4rem]">{footer}</div>
          </div>
        ) : (
          text
        )}
      </div>
      <Failure message={refusal} />
    </div>
  )
}
