import { Failure } from '@/components/form/Failure'
import type { Refusal } from '@/types/Refusal'

interface NameFieldProps {
  value: string
  onChange: (value: string) => void
  refusal: Refusal
  placeholder: string
  autoFocus?: boolean
  label?: string
  labelHidden?: boolean
  mono?: boolean // Set in a monospaced face, for a value read the way a shell shows it.
}

export function NameField({
  value,
  onChange,
  refusal,
  placeholder,
  autoFocus = true,
  label = 'Name',
  labelHidden = false,
  mono = false,
}: NameFieldProps) {
  return (
    <div className="flex flex-col gap-2">
      <label className="flex flex-col gap-[0.3rem] text-fg-faint">
        <span className={labelHidden ? 'sr-only' : undefined}>{label}</span>
        <input
          className={`rounded-sm bg-fg/6 px-[0.4rem] py-[0.25rem] font-medium text-fg outline-none placeholder:text-fg/30 focus:bg-fg/9 aria-invalid:ring-1 aria-invalid:ring-danger ${mono ? 'font-mono text-[0.72rem]' : ''}`}
          spellCheck={mono ? false : undefined}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          aria-invalid={refusal ? true : undefined}
          placeholder={placeholder}
          required
          autoFocus={autoFocus}
        />
      </label>
      <Failure message={refusal} />
    </div>
  )
}
