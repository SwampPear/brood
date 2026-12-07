'use client'

import { useState, type FormEvent } from 'react'
import { Button } from '@/components/core/form/Button'
import { NameField } from '@/components/core/form/NameField'
import type { Refusal } from '@/types/Refusal'

interface RenameFormProps {
  name: string
  placeholder: string
  onRename: (to: string) => Promise<Refusal>
}

export function RenameForm({ name, placeholder, onRename }: RenameFormProps) {
  const [draftName, setDraftName] = useState(name)
  const [refusal, setRefusal] = useState<Refusal>(null)
  const renamed = draftName.trim()

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setRefusal(await onRename(renamed))
  }

  return (
    <form className="flex max-w-80 flex-col gap-[0.6rem]" onSubmit={submit}>
      <NameField
        value={draftName}
        onChange={(next) => {
          setDraftName(next)
          setRefusal(null)
        }}
        refusal={refusal}
        placeholder={placeholder}
        autoFocus={false}
      />
      <Button submit disabled={!renamed || renamed === name}>
        Rename
      </Button>
    </form>
  )
}
