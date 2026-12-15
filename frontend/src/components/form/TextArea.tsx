interface TextAreaProps {
  value: string
  onChange: (value: string) => void
  placeholder: string
  label: string
}

export function TextArea({ value, onChange, placeholder, label }: TextAreaProps) {
  return (
    <textarea
      className="min-h-16 resize-y rounded-sm bg-fg/6 px-pad py-[0.25rem] text-fg outline-none placeholder:text-fg/30 focus:bg-fg/9"
      aria-label={label}
      value={value}
      onChange={(event) => onChange(event.target.value)}
      placeholder={placeholder}
    />
  )
}
