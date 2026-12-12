'use client'

import { useState } from 'react'
import { Button } from '@/components/core/form/Button'
import { Caption } from '@/components/core/form/Caption'
import { Failure } from '@/components/core/form/Failure'
import { NumberField } from '@/components/core/form/NumberField'
import { FormColumn } from '@/components/core/form/FormColumn'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'

export function WorktreesPanel() {
  const workspace = useWorkspace()
  const profile = workspace.profile
  const [days, setDays] = useState(String(profile?.sleepAfterDays ?? ''))
  const form = useRefusableSubmit()
  if (!profile) return null

  const chosen = Number(days)
  const valid = days.trim() !== '' && Number.isInteger(chosen)

  return (
    <FormColumn>
      <form className="flex flex-col gap-5" onSubmit={form.onFormSubmit(() => workspace.updateProfile({ sleepAfterDays: chosen }))}>
        <Caption name="Sleep Dormant Worktrees" hint="Clean, idle worktrees leave disk until reopened. Branches are kept. 0 turns this off.">
          <div className="flex items-center gap-[0.5rem] font-normal text-ink-faint">
            <NumberField
              label="Days before a worktree sleeps"
              value={days}
              onChange={form.changing(setDays)}
              min={0}
              max={365}
              invalid={Boolean(form.refusal)}
            />
            days
          </div>
          <Failure message={form.refusal} />
        </Caption>
        <Button submit disabled={!valid || chosen === profile.sleepAfterDays}>
          Save
        </Button>
      </form>
    </FormColumn>
  )
}
