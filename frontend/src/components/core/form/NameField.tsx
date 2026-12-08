import type { Refusal } from '@/types/Refusal'
import { cx } from '@/utils/Cx'

interface NameFieldProps {
  value: string
  onChange: (value: string) => void
  refusal: Refusal
  placeholder: string
  autoFocus?: boolean
  label?: string
  labelHidden?: boolean
  // Set in the terminal's face, for a value read the way a shell shows it.
  mono?: boolean
  required?: boolean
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
  required = true,
}: NameFieldProps) {
  return (
    <div className="flex flex-col gap-2">
      <label className="flex flex-col gap-[0.3rem] text-ink-faint">
        <span className={cx(labelHidden && 'sr-only')}>{label}</span>
        <input
          className={cx(
            'rounded-sm bg-ink/6 px-[0.4rem] py-[0.25rem] font-medium text-ink outline-none placeholder:text-ink/30 focus:bg-ink/9 aria-invalid:ring-1 aria-invalid:ring-danger',
            mono && 'font-mono text-[0.72rem]',
          )}
          spellCheck={mono ? false : undefined}
          value={value}
          onChange={(event) => onChange(event.target.value)}
          aria-invalid={refusal ? true : undefined}
          placeholder={placeholder}
          required={required}
          autoFocus={autoFocus}
        />
      </label>
      {refusal && (
        <p className="m-0 text-danger" role="alert">
          {refusal}
        </p>
      )}
    </div>
  )
}
