'use client'

import { useState } from 'react'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { NumberField } from '@/components/core/form/NumberField'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { Caption, Panel } from './Layout'

export function WorktreesPanel() {
  const workspace = useWorkspace()
  const profile = workspace.profile
  const [days, setDays] = useState(String(profile?.sleepAfterDays ?? ''))
  const form = useRefusableSubmit()
  if (!profile) return null

  const chosen = Number(days)
  const valid = days.trim() !== '' && Number.isInteger(chosen)

  return (
    <Panel>
      <form className="flex flex-col gap-5" onSubmit={form.onFormSubmit(() => workspace.updateProfile({ sleepAfterDays: chosen }))}>
        <Caption
          name="Sleep Dormant Worktrees"
          hint="A worktree left this many days without a commit or a git command, and with nothing uncommitted, is taken off disk. Its branch and its ignored files such as .env are kept, and opening the branch wakes it. 0 never puts one to sleep on its own."
        >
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
    </Panel>
  )
}
