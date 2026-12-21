'use client'

import { type ReactNode, useId, useRef, useState } from 'react'
import { ROW_INTERACTIVE, ROW_LAYOUT } from '@/components/core/Row'
import { Icon, type IconName } from '@/components/icon/Icon'

interface SettingsSection {
  id: string
  label: string
  icon: IconName
  panel: ReactNode
}

interface SettingsGroup {
  label: string
  sections: SettingsSection[]
}

// The page a tab of settings is drawn on: its sections listed down the side, and the one chosen beside them. Every section stays mounted, so an unsaved edit survives a look at another. The columns follow the width of the tab rather than the window, since the app's sidebar and terminal share the window with it.
export function SettingsPage({ label, groups }: { label: string; groups: SettingsGroup[] }) {
  const pageId = useId()
  const page = useRef<HTMLDivElement>(null)
  const sections = groups.flatMap((group) => group.sections)
  const [chosenId, setChosenId] = useState(sections[0].id)

  const choose = (id: string) => {
    setChosenId(id)
    page.current?.scrollTo({ top: 0 })
  }

  return (
    <div ref={page} className="@container min-h-0 flex-1 overflow-auto px-6 pt-12 pb-24 text-xs">
      <div className="grid items-start gap-x-8 gap-y-6 @lg:grid-cols-[10rem_minmax(0,1fr)] @5xl:grid-cols-[minmax(0,1fr)_minmax(0,36rem)_minmax(0,1fr)]">
        <nav aria-label={label} className="flex flex-col gap-4 @lg:sticky @lg:top-0 @5xl:w-44 @5xl:justify-self-end">
          {groups.map((group) => (
            <div key={group.label} className="flex flex-col gap-inset">
              <h2 className="m-0 px-pad text-[0.7rem] font-semibold text-fg-faint">{group.label}</h2>
              <div role="tablist" aria-label={group.label} aria-orientation="vertical" className="flex flex-col gap-inset">
                {group.sections.map((section) => (
                  <button
                    key={section.id}
                    type="button"
                    role="tab"
                    aria-selected={section.id === chosenId}
                    aria-controls={`${pageId}-${section.id}`}
                    onClick={() => choose(section.id)}
                    className={`${ROW_LAYOUT} ${ROW_INTERACTIVE} w-full text-left`}
                  >
                    <Icon name={section.icon} size={14} className="shrink-0" />
                    {section.label}
                  </button>
                ))}
              </div>
            </div>
          ))}
        </nav>
        {sections.map((section) => (
          <div
            key={section.id}
            id={`${pageId}-${section.id}`}
            role="tabpanel"
            aria-label={section.label}
            hidden={section.id !== chosenId}
            className="flex w-full max-w-xl min-w-0 flex-col gap-1.5"
          >
            <h2 className="m-0 text-sm font-semibold text-fg">{section.label}</h2>
            {section.panel}
          </div>
        ))}
      </div>
    </div>
  )
}

export function NoSettings({ children }: { children: ReactNode }) {
  return <div className="p-inset text-xs text-fg/60">{children}</div>
}
