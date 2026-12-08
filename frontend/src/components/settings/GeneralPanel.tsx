'use client'

import { useRouter } from 'next/navigation'
import { useState, type FormEvent } from 'react'
import { Confirm } from '@/components/core/dialog/Confirm'
import { Button } from '@/components/core/form/Button'
import { ColorField } from '@/components/core/form/ColorField'
import { NameField } from '@/components/core/form/NameField'
import { Icon } from '@/components/core/icon/Icon'
import { ROW } from '@/components/core/surface/Row'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Profile } from '@/types/Profile'
import type { Refusal } from '@/types/Refusal'
import type { Theme } from '@/types/Theme'
import { cx } from '@/utils/Cx'
import { OPAL_HUES } from '@/utils/Opal'
import { THEMES } from '@/utils/Themes'
import { Caption, Failure, Group, Hint, Panel } from './Layout'

// A theme shown as a small window drawn in it, since what is chosen between is how the app looks rather than five hexes.
function Preview({ theme }: { theme: Theme }) {
  const { colors } = theme
  return (
    <span
      aria-hidden
      className="flex h-7 w-11 shrink-0 overflow-hidden rounded-sm border"
      style={{ background: colors['sand-200'], borderColor: colors['sand-400'] }}
    >
      <span className="w-1/3" style={{ background: colors['sand-50'] }} />
      <span className="flex flex-1 flex-col justify-center gap-[3px] px-[4px]">
        <span className="h-[3px] rounded-full" style={{ background: colors.ink }} />
        <span className="h-[3px] w-2/3 rounded-full" style={{ background: colors['ink-faint'] }} />
        <span className="h-[3px] w-1/3 rounded-full" style={{ background: colors['opal-violet'] }} />
      </span>
    </span>
  )
}

export function GeneralPanel() {
  const workspace = useWorkspace()
  const router = useRouter()
  const profile = workspace.profile
  const [draft, setDraft] = useState({ name: profile?.name ?? '', theme: profile?.theme ?? '', color: profile?.color ?? '' })
  const [refusal, setRefusal] = useState<Refusal>(null)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  if (!profile) return null

  const name = draft.name.trim()
  const changes: Partial<Profile> = {
    ...(name !== profile.name && { name }),
    ...(draft.theme !== profile.theme && { theme: draft.theme }),
    ...(draft.color !== profile.color && { color: draft.color }),
  }
  const change = (next: Partial<typeof draft>) => {
    setDraft((current) => ({ ...current, ...next }))
    setRefusal(null)
  }
  const submit = async (event: FormEvent) => {
    event.preventDefault()
    setRefusal(await workspace.updateProfile(changes))
  }

  return (
    <Panel>
      <form className="flex flex-col gap-5" onSubmit={submit}>
        <Caption name="Profile">
          <div className="max-w-80 font-normal">
            <NameField
              value={draft.name}
              onChange={(next) => change({ name: next })}
              refusal={null}
              placeholder="you"
              autoFocus={false}
              labelHidden
            />
          </div>
        </Caption>

        <Caption name="Theme" hint="Edit brood's color scheme.">
          <div role="radiogroup" aria-label="Theme" className="flex max-w-80 flex-col gap-px">
            {THEMES.map((theme) => (
              <button
                key={theme.id}
                type="button"
                role="radio"
                aria-checked={theme.id === draft.theme}
                onClick={() => change({ theme: theme.id })}
                className={cx(ROW, 'w-full pt-[0.4rem] pb-[0.4rem] text-left text-sm aria-checked:bg-ink/10 aria-checked:text-ink')}
              >
                <Preview theme={theme} />
                {theme.name}
                {theme.id === draft.theme && <Icon name="check" size={14} className="ml-auto text-ink-faint" />}
              </button>
            ))}
          </div>
        </Caption>

        <Caption name="Color" hint="Edit this profile's color.">
          <ColorField label="Color" value={draft.color} colors={OPAL_HUES} onChange={(color) => change({ color })} />
        </Caption>
        <Failure refusal={refusal} />

        <Button submit disabled={!name || Object.keys(changes).length === 0}>
          Save
        </Button>
      </form>

      <Group legend="Danger Zone" danger>
        <Hint>This profile and its settings are deleted.</Hint>
        <Button danger onClick={() => setConfirmingDelete(true)}>
          Delete Profile…
        </Button>
      </Group>

      {confirmingDelete && (
        <Confirm
          title={`Delete ${profile.name}?`}
          description="Remove this profile and its settings."
          confirmLabel="Delete Profile"
          onConfirm={async () => {
            if (await workspace.deleteProfile(profile.name)) router.push('/')
          }}
          onClose={() => setConfirmingDelete(false)}
        />
      )}
    </Panel>
  )
}
