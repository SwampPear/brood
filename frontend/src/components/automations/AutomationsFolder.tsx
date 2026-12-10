'use client'

import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Icon } from '@/components/core/icon/Icon'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import { Menu, type MenuAction, type MenuSection } from '@/components/core/menu/Menu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { ROW } from '@/components/core/surface/Row'
import { useAutomations } from '@/hooks/automations/useAutomations'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { cx } from '@/utils/Cx'

// The project's automations folder, shown above its notes: a row for each automation, opened in a tab as a note is.
export function AutomationsFolder({ project }: { project: string }) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const automations = useAutomations(project, workspace.automationsHeard)
  const [expanded, setExpanded] = useState(false)
  const [naming, setNaming] = useState(false)
  const shownTab = tabs.tabs.find((tab) => tab.id === tabs.activeId)
  const shownName = shownTab?.kind === 'automation' ? shownTab.name : null

  const sections: MenuSection<MenuAction>[] = [
    { actions: [{ id: 'new-automation', label: 'New Automation', icon: 'plus', onSelect: () => setNaming(true) }] },
  ]

  return (
    <nav className="flex flex-col gap-inset text-sm select-none" aria-label="Automations">
      <ContextMenu label="Automations" sections={sections}>
        <div
          className={cx(ROW, 'group pr-[calc(0.4rem-3px)]')}
          role="button"
          aria-label="Automations"
          tabIndex={0}
          aria-expanded={expanded}
          onClick={() => setExpanded(!expanded)}
          onKeyDown={(event) => event.key === 'Enter' && setExpanded(!expanded)}
        >
          <Icon name="bolt" size={14} className="shrink-0" />
          <span className="min-w-0 truncate">Automations</span>
          {/* The row behind would open or shut the folder on the same press. */}
          <span className="ml-auto flex" onClick={(event) => event.stopPropagation()}>
            <Menu label="Automations" sections={sections} align="end" anchorLabel="Options for Automations" anchorClass={ICON_BUTTON_ANCHOR}>
              <Icon name="more" size={14} />
            </Menu>
          </span>
        </div>
      </ContextMenu>
      {expanded && automations.automations.length > 0 && (
        <ul className="m-0 flex list-none flex-col gap-inset p-0" role="listbox" aria-label="Automations">
          {automations.automations.map((one) => (
            <li
              key={one.name}
              className={cx(ROW, 'pl-[calc(0.4rem+0.85rem)] aria-selected:bg-ink/10 aria-selected:text-ink')}
              role="option"
              tabIndex={0}
              aria-label={one.name}
              aria-selected={one.name === shownName}
              onClick={() => tabs.openAutomation(one.name)}
              onKeyDown={(event) => event.key === 'Enter' && tabs.openAutomation(one.name)}
            >
              <Icon name="bolt" size={14} className={cx('shrink-0', !one.active && 'opacity-40')} />
              <span className="min-w-0 truncate">{one.name}</span>
            </li>
          ))}
        </ul>
      )}
      {naming && (
        <NamePrompt
          title="New Automation"
          confirmLabel="Create"
          placeholder="ticket-triage"
          onSubmit={async (name) => {
            if (automations.automations.some((one) => one.name === name)) return `${name} is taken.`
            setExpanded(true)
            tabs.openAutomation(name)
            return null
          }}
          onClose={() => setNaming(false)}
        />
      )}
    </nav>
  )
}
