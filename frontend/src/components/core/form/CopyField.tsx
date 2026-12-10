'use client'

import { useState } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { useTimeout } from '@/hooks/core/useTimeout'
import { cx } from '@/utils/Cx'

const COPIED_SHOWN_MS = 1600

interface CopyFieldProps {
  label: string
  value: string
  labelHidden?: boolean
  mono?: boolean
}

export function CopyField({ label, value, labelHidden = false, mono = false }: CopyFieldProps) {
  const [copied, setCopied] = useState(false)
  const settle = useTimeout()

  const copy = async () => {
    await navigator.clipboard.writeText(value)
    setCopied(true)
    settle.start(() => setCopied(false), COPIED_SHOWN_MS)
  }

  return (
    <label className="flex flex-col gap-[0.3rem] text-ink-faint">
      <span className={cx(labelHidden && 'sr-only')}>{label}</span>
      <span className="flex items-center gap-1 rounded-sm bg-ink/6 py-[0.25rem] pr-[0.25rem] pl-[0.4rem] focus-within:bg-ink/9">
        <input
          className={cx('min-w-0 flex-1 bg-transparent font-medium text-ink outline-none', mono && 'font-mono text-[0.72rem]')}
          value={value}
          readOnly
          spellCheck={false}
          onFocus={(event) => event.target.select()}
        />
        <button
          type="button"
          className={cx(
            'grid size-5 shrink-0 cursor-pointer place-items-center rounded-sm transition-colors hover:bg-ink/6 focus-visible:bg-ink/9 focus-visible:outline-none',
            copied ? 'text-ink/70' : 'text-ink/35 hover:text-ink/60',
          )}
          aria-label={copied ? 'Copied' : `Copy ${label}`}
          onClick={() => void copy()}
        >
          <Icon name={copied ? 'check' : 'copy'} size={13} />
        </button>
      </span>
      <span className="sr-only" aria-live="polite">
        {copied ? 'Copied' : ''}
      </span>
    </label>
  )
}
