'use client'

import { ContextMenu } from '@/components/core/ContextMenu'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { TreeRow } from '@/components/explorer/TreeRow'
import { Failure } from '@/components/form/Failure'
import { Icon } from '@/components/icon/Icon'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useToggled } from '@/hooks/explorer/useToggled'
import { useTree } from '@/hooks/explorer/useTree'
import { useTabs } from '@/hooks/tabs/useTabs'
import { PROJECT_ROOT } from '@/types/Tree'
import { NEW_AGENT_TEXT } from '@/utils/agents/AgentFile'
import { AGENT_ICON, agentPathOf, agentTreeOf, untitledName } from '@/utils/agents/Agents'
import { menuOf, section } from '@/utils/core/Menus'
import { createDoc } from '@/utils/doc/Docs'
import { flatten } from '@/utils/explorer/Rows'
import { displayName } from '@/utils/file/Files'

// The project's agents, over its files. A new one is a file from the start, so it is saved and listed as every other is.
export function AgentsTree() {
  const { project, roots } = useTree()
  const tabs = useTabs()
  const { toggled, toggle } = useToggled()
  const making = useAttempt()
  if (project === null) return null
  const tree = agentTreeOf(roots)

  const make = () =>
    void making.attempt(async () => {
      const path = agentPathOf(untitledName(tree.entries.map((entry) => displayName(entry.name))))
      await createDoc(PROJECT_ROOT, path, NEW_AGENT_TEXT)
      tabs.openFile(PROJECT_ROOT, path)
    })

  const add = (
    <button
      type="button"
      className={`${ICON_BUTTON} ml-auto`}
      aria-label="New Agent"
      title="New Agent"
      disabled={making.busy}
      onClick={(event) => {
        event.stopPropagation()
        make()
      }}
      onKeyDown={(event) => event.stopPropagation()}
    >
      <Icon name="plus" size={12} />
    </button>
  )

  return (
    <>
      <ContextMenu label="Agents" sections={menuOf(section({ id: 'new-agent', label: 'New Agent', icon: 'plus', onSelect: make }))}>
        <div role="tree" aria-label="Agents" className="flex max-h-1/3 shrink-0 flex-col gap-px overflow-y-auto">
          {flatten([tree], toggled).map((row) => (
            <TreeRow
              key={row.key}
              row={row}
              icon={AGENT_ICON}
              selected={row.key === tabs.activeId}
              action={row.kind === 'group' && add}
              onActivate={() => (row.kind === 'file' ? tabs.openFile(row.root, row.path) : toggle(row.key))}
            />
          ))}
        </div>
      </ContextMenu>
      <Failure message={making.failure} className="px-pad text-xs" />
    </>
  )
}
