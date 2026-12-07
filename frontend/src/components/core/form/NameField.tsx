import type { Refusal } from '@/types/Refusal'

interface ProjectNameFieldProps {
  value: string
  onChange: (value: string) => void
  refusal: Refusal
}

export function ProjectNameField({ value, onChange, refusal }: ProjectNameFieldProps) {
  return (
    <div className="flex flex-col gap-2">
      <label className="flex flex-col gap-1 text-xs text-ink-faint">
        Name
        <input
          className="rounded-sm border border-ink/10 bg-ink/4 px-2 py-1.5 text-sm text-ink outline-none focus:border-ink/25 aria-invalid:border-danger"
          value={value}
          onChange={(event) => onChange(event.target.value)}
          aria-invalid={refusal ? true : undefined}
          placeholder="handbook"
          required
          autoFocus
        />
      </label>
      {refusal && (
        <p className="m-0 text-xs text-danger" role="alert">
          {refusal}
        </p>
      )}
    </div>
  )
}
