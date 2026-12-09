'use client'

import { useState } from 'react'
import { Button } from '@/components/core/form/Button'
import { Failure } from '@/components/core/form/Failure'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { Caption, Panel } from './Layout'

const FIELD =
  'w-20 rounded-sm bg-ink/6 px-[0.4rem] py-[0.25rem] font-medium text-ink outline-none focus:bg-ink/9 aria-invalid:ring-1 aria-invalid:ring-danger'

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
          <label className="flex items-center gap-[0.5rem] font-normal text-ink-faint">
            <input
              className={FIELD}
              type="number"
              min={0}
              max={365}
              value={days}
              onChange={(event) => form.changing(setDays)(event.target.value)}
              aria-invalid={form.refusal ? true : undefined}
              aria-label="Days before a worktree sleeps"
            />
            days
          </label>
          <Failure message={form.refusal} />
        </Caption>
        <Button submit disabled={!valid || chosen === profile.sleepAfterDays}>
          Save
        </Button>
      </form>
    </Panel>
  )
}
