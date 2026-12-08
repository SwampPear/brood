'use client'

import { useState } from 'react'
import { Button } from '@/components/core/form/Button'
import { NameField } from '@/components/core/form/NameField'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import type { Refusal } from '@/types/Refusal'

interface RenameFormProps {
  name: string
  placeholder: string
  onRename: (to: string) => Promise<Refusal>
}

export function RenameForm({ name, placeholder, onRename }: RenameFormProps) {
  const [draftName, setDraftName] = useState(name)
  const form = useRefusableSubmit()
  const renamed = draftName.trim()

  return (
    <form className="flex max-w-80 flex-col gap-[0.6rem]" onSubmit={form.onFormSubmit(() => onRename(renamed))}>
      <NameField value={draftName} onChange={form.changing(setDraftName)} refusal={form.refusal} placeholder={placeholder} autoFocus={false} />
      <Button submit disabled={!renamed || renamed === name}>
        Rename
      </Button>
    </form>
  )
}
