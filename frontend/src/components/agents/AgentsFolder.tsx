'use client'

import { useState } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { ContextMenu } from '@/components/core/menu/ContextMenu'
import { Menu, type MenuAction, type MenuSection } from '@/components/core/menu/Menu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { ROW } from '@/components/core/surface/Row'
import { useAgents } from '@/hooks/agents/useAgents'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { untitledAgentName } from '@/utils/agents/AgentNames'
import { cx } from '@/utils/core/Cx'

// The project's agents folder, shown above its notes: a row for each agent, opened in a tab as a note is.
export function AgentsFolder({ project }: { project: string }) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const agents = useAgents(project, workspace.agentsHeard)
  const [expanded, setExpanded] = useState(false)
  const shownTab = tabs.tabs.find((tab) => tab.id === tabs.activeId)
  const shownName = shownTab?.kind === 'agent' ? shownTab.name : null

  const openUntitled = () => {
    const drafts = tabs.tabs.flatMap((tab) => (tab.kind === 'agent' ? [tab.name] : []))
    setExpanded(true)
    tabs.openAgent(untitledAgentName([...agents.agents.map((one) => one.name), ...drafts]))
  }

  const sections: MenuSection<MenuAction>[] = [{ actions: [{ id: 'new-agent', label: 'New Agent', icon: 'plus', onSelect: openUntitled }] }]

  return (
    <nav className="flex flex-col gap-inset text-sm select-none" aria-label="Agents">
      <ContextMenu label="Agents" sections={sections}>
        <div
          className={cx(ROW, 'group pr-[calc(0.4rem-3px)]')}
          role="button"
          aria-label="Agents"
          tabIndex={0}
          aria-expanded={expanded}
          onClick={() => setExpanded(!expanded)}
          onKeyDown={(event) => event.key === 'Enter' && setExpanded(!expanded)}
        >
          <Icon name="bolt" size={14} className="shrink-0" />
          <span className="min-w-0 truncate">Agents</span>
          {/* The row behind would open or shut the folder on the same press. */}
          <span className="ml-auto flex" onClick={(event) => event.stopPropagation()}>
            <Menu label="Agents" sections={sections} align="end" anchorLabel="Options for Agents" anchorClass={ICON_BUTTON_ANCHOR}>
              <Icon name="more" size={14} />
            </Menu>
          </span>
        </div>
      </ContextMenu>
      {expanded && agents.agents.length > 0 && (
        <ul className="m-0 flex list-none flex-col gap-inset p-0" role="listbox" aria-label="Agents">
          {agents.agents.map((one) => (
            <li
              key={one.name}
              className={cx(ROW, 'pl-[calc(0.4rem+0.85rem)] aria-selected:bg-ink/10 aria-selected:text-ink')}
              role="option"
              tabIndex={0}
              aria-label={one.name}
              aria-selected={one.name === shownName}
              onClick={() => tabs.openAgent(one.name)}
              onKeyDown={(event) => event.key === 'Enter' && tabs.openAgent(one.name)}
            >
              <Icon name="bolt" size={14} className="shrink-0" />
              <span className="min-w-0 truncate">{one.name}</span>
            </li>
          ))}
        </ul>
      )}
    </nav>
  )
}
