import { Icon, type IconName } from '@/components/core/icon/Icon'
import { cx } from '@/utils/core/Cx'

interface NumberFieldProps {
  label: string
  value: string
  onChange: (value: string) => void
  min: number
  max: number
  invalid?: boolean
}

const clamp = (value: number, min: number, max: number) => Math.min(max, Math.max(min, value))

export function NumberField({ label, value, onChange, min, max, invalid = false }: NumberFieldProps) {
  const current = value.trim() === '' ? NaN : Number(value)
  const stepTo = (delta: number) => onChange(String(Number.isFinite(current) ? clamp(Math.round(current) + delta, min, max) : min))

  return (
    <span
      className={cx(
        'inline-flex w-fit items-center gap-[0.15rem] rounded-sm bg-ink/6 p-[0.2rem] focus-within:bg-ink/9',
        invalid && 'ring-1 ring-danger',
      )}
    >
      <StepButton icon="minus" label={`Decrease ${label}`} disabled={current <= min} onClick={() => stepTo(-1)} />
      <input
        className="w-10 [appearance:textfield] bg-transparent text-center font-medium text-ink tabular-nums outline-none [&::-webkit-inner-spin-button]:appearance-none [&::-webkit-outer-spin-button]:appearance-none"
        type="number"
        inputMode="numeric"
        min={min}
        max={max}
        step={1}
        value={value}
        onChange={(event) => onChange(event.target.value)}
        aria-invalid={invalid ? true : undefined}
        aria-label={label}
      />
      <StepButton icon="plus" label={`Increase ${label}`} disabled={current >= max} onClick={() => stepTo(1)} />
    </span>
  )
}

function StepButton({ icon, label, disabled, onClick }: { icon: IconName; label: string; disabled: boolean; onClick: () => void }) {
  return (
    <button
      type="button"
      tabIndex={-1}
      className="grid size-5 shrink-0 cursor-pointer place-items-center rounded-sm text-ink/45 transition-colors hover:bg-ink/6 hover:text-ink/75 disabled:cursor-default disabled:bg-transparent disabled:text-ink/20"
      aria-label={label}
      disabled={disabled}
      onClick={onClick}
    >
      <Icon name={icon} size={12} />
    </button>
  )
}
