'use client'

import { useState } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import { Menu, type MenuAction, type MenuSection } from '@/components/core/menu/Menu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { ROW } from '@/components/core/surface/Row'
import { useProcedures } from '@/hooks/procedures/useProcedures'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { untitledAutomationName } from '@/utils/AutomationNames'
import { cx } from '@/utils/Cx'

// The project's procedures folder, shown above its notes: a row for each procedure, opened in a tab as a note is.
export function ProceduresFolder({ project }: { project: string }) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const procedures = useProcedures(project, workspace.proceduresHeard)
  const [expanded, setExpanded] = useState(false)
  const shownTab = tabs.tabs.find((tab) => tab.id === tabs.activeId)
  const shownName = shownTab?.kind === 'procedure' ? shownTab.name : null

  const openUntitled = () => {
    const drafts = tabs.tabs.flatMap((tab) => (tab.kind === 'procedure' ? [tab.name] : []))
    setExpanded(true)
    tabs.openProcedure(untitledAutomationName([...procedures.procedures.map((one) => one.name), ...drafts]))
  }

  const sections: MenuSection<MenuAction>[] = [{ actions: [{ id: 'new-procedure', label: 'New Procedure', icon: 'plus', onSelect: openUntitled }] }]

  return (
    <nav className="flex flex-col gap-inset text-sm select-none" aria-label="Procedures">
      <ContextMenu label="Procedures" sections={sections}>
        <div
          className={cx(ROW, 'group pr-[calc(0.4rem-3px)]')}
          role="button"
          aria-label="Procedures"
          tabIndex={0}
          aria-expanded={expanded}
          onClick={() => setExpanded(!expanded)}
          onKeyDown={(event) => event.key === 'Enter' && setExpanded(!expanded)}
        >
          <Icon name="workflow" size={14} className="shrink-0" />
          <span className="min-w-0 truncate">Procedures</span>
          {/* The row behind would open or shut the folder on the same press. */}
          <span className="ml-auto flex" onClick={(event) => event.stopPropagation()}>
            <Menu label="Procedures" sections={sections} align="end" anchorLabel="Options for Procedures" anchorClass={ICON_BUTTON_ANCHOR}>
              <Icon name="more" size={14} />
            </Menu>
          </span>
        </div>
      </ContextMenu>
      {expanded && procedures.procedures.length > 0 && (
        <ul className="m-0 flex list-none flex-col gap-inset p-0" role="listbox" aria-label="Procedures">
          {procedures.procedures.map((one) => (
            <li
              key={one.name}
              className={cx(ROW, 'pl-[calc(0.4rem+0.85rem)] aria-selected:bg-ink/10 aria-selected:text-ink')}
              role="option"
              tabIndex={0}
              aria-label={one.name}
              aria-selected={one.name === shownName}
              onClick={() => tabs.openProcedure(one.name)}
              onKeyDown={(event) => event.key === 'Enter' && tabs.openProcedure(one.name)}
            >
              <Icon name="workflow" size={14} className={cx('shrink-0', !one.active && 'opacity-40')} />
              <span className="min-w-0 truncate">{one.name}</span>
            </li>
          ))}
        </ul>
      )}
    </nav>
  )
}
