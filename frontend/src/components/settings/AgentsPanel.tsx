'use client'

import { useEffect, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { Icon } from '@/components/core/icon/Icon'
import { Menu } from '@/components/core/menu/Menu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { AgentId, AgentInfo } from '@/types/Agent'
import type { Refusal } from '@/types/Refusal'
import { AGENTS } from '@/utils/Agents'
import { cx } from '@/utils/Cx'
import { AgentDialog } from './AgentDialog'
import { Caption, Failure, Panel } from './Layout'
import { PanelRow, PanelTable } from './PanelTable'

export function AgentsPanel() {
  const workspace = useWorkspace()
  const [agents, setAgents] = useState<AgentInfo[]>([])
  const [editing, setEditing] = useState<AgentInfo | null>(null)
  const [refusal, setRefusal] = useState<Refusal>(null)

  useEffect(() => {
    void broodApi.agents().then(setAgents)
  }, [])

  const profile = workspace.profile
  if (!profile) return null
  const written = (id: AgentId) => profile.agentCommands[id] ?? ''
  const write = (id: AgentId, line: string) => workspace.updateProfile({ agentCommands: { [id]: line } })

  return (
    <Panel>
      <Caption
        name="Terminal Agents"
        hint="The agents a terminal here can open as, and the line each is handed once its shell has spoken. Left empty, an agent runs the default line."
      >
        <PanelTable>
          {agents.map((agent) => {
            const { label, icon } = AGENTS[agent.id]
            return (
              <PanelRow
                key={agent.id}
                icon={<Icon name={icon} size={18} />}
                label={label}
                hint={written(agent.id) || agent.defaultCommand}
                meta={written(agent.id) ? undefined : 'Default'}
                actions={
                  <Menu
                    label={label}
                    anchorLabel={`Options for ${label}`}
                    anchorClass={cx(ICON_BUTTON_ANCHOR, 'ml-0!')}
                    align="end"
                    sections={[
                      {
                        actions: [
                          { id: 'edit', label: 'Edit agent', icon: 'terminal', onSelect: () => setEditing(agent) },
                          {
                            id: 'default',
                            label: 'Reset to default',
                            icon: 'rotate-ccw',
                            disabled: !written(agent.id),
                            onSelect: async () => setRefusal(await write(agent.id, '')),
                          },
                        ],
                      },
                    ]}
                  >
                    <Icon name="ellipsis-vertical" size={14} />
                  </Menu>
                }
              />
            )
          })}
        </PanelTable>
      </Caption>
      <Failure refusal={refusal} />

      {editing && (
        <AgentDialog
          label={AGENTS[editing.id].label}
          command={written(editing.id)}
          defaultCommand={editing.defaultCommand}
          onSave={(line) => write(editing.id, line)}
          onClose={() => setEditing(null)}
        />
      )}
    </Panel>
  )
}
