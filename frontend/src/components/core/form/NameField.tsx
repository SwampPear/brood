import type { Refusal } from '@/types/Refusal'

interface NameFieldProps {
  value: string
  onChange: (value: string) => void
  refusal: Refusal
  placeholder: string
  autoFocus?: boolean
}

export function NameField({ value, onChange, refusal, placeholder, autoFocus = true }: NameFieldProps) {
  return (
    <div className="flex flex-col gap-2">
      <label className="flex flex-col gap-[0.3rem] text-ink-faint">
        Name
        <input
          className="rounded-sm bg-ink/6 px-[0.4rem] py-[0.25rem] font-medium text-ink outline-none placeholder:text-ink/30 focus:bg-ink/9 aria-invalid:ring-1 aria-invalid:ring-danger"
          value={value}
          onChange={(event) => onChange(event.target.value)}
          aria-invalid={refusal ? true : undefined}
          placeholder={placeholder}
          required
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
