'use client'

import { useState } from 'react'
import { ColorField } from '@/components/core/form/ColorField'
import { Icon } from '@/components/core/icon/Icon'
import { ROW } from '@/components/core/surface/Row'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Profile } from '@/types/Profile'
import type { Refusal } from '@/types/Refusal'
import type { Theme } from '@/types/Theme'
import { cx } from '@/utils/Cx'
import { OPAL_HUES } from '@/utils/Opal'
import { THEMES } from '@/utils/Themes'
import { Caption, Failure, Panel } from './Layout'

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

export function AppearancePanel() {
  const workspace = useWorkspace()
  const [refusal, setRefusal] = useState<Refusal>(null)
  const profile = workspace.profile
  if (!profile) return null

  const save = async (changes: Partial<Profile>) => setRefusal(await workspace.updateProfile(changes))

  return (
    <Panel>
      <Caption name="Theme" hint="The chrome and everything in it. It is yours rather than the project's, so it follows you between them.">
        <div role="radiogroup" aria-label="Theme" className="flex max-w-80 flex-col gap-px">
          {THEMES.map((theme) => {
            const chosen = theme.id === profile.theme
            return (
              <button
                key={theme.id}
                type="button"
                role="radio"
                aria-checked={chosen}
                onClick={() => !chosen && void save({ theme: theme.id })}
                className={cx(ROW, 'w-full text-left text-sm aria-checked:bg-ink/10 aria-checked:text-ink')}
              >
                <Preview theme={theme} />
                {theme.name}
                {chosen && <Icon name="check" size={14} className="ml-auto text-ink-faint" />}
              </button>
            )
          })}
        </div>
      </Caption>

      <Caption name="Color" hint="What this profile is known by in the top bar and the profile menu.">
        <ColorField label="Color" value={profile.color} colors={OPAL_HUES} onChange={(color) => void save({ color })} />
      </Caption>
      <Failure refusal={refusal} />
    </Panel>
  )
}
