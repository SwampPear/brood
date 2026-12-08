'use client'

import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Icon } from '@/components/core/icon/Icon'
import { Menu } from '@/components/core/menu/Menu'
import { ICON_BUTTON_ANCHOR } from '@/components/core/surface/IconButton'
import { agentLookOf } from '@/components/terminal/AgentLooks'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { AgentInfo } from '@/types/Agent'
import type { Refusal } from '@/types/Refusal'
import { cx } from '@/utils/Cx'
import { Caption, Failure, Panel } from './Layout'
import { PanelRow, PanelTable } from './PanelTable'

const failureOf = (error: unknown) => (error instanceof Error ? error.message : String(error))

export function AgentsPanel() {
  const workspace = useWorkspace()
  const [editing, setEditing] = useState<AgentInfo | null>(null)
  const [refusal, setRefusal] = useState<Refusal>(null)

  const profile = workspace.profile
  if (!profile) return null
  const written = (id: string) => profile.agentCommands[id] ?? ''
  const write = (id: string, command: string) => workspace.updateProfile({ agentCommands: { [id]: command } })
  const reset = async (id: string) => {
    try {
      setRefusal(await write(id, ''))
    } catch (error) {
      setRefusal(failureOf(error))
    }
  }

  return (
    <Panel>
      <Caption
        name="Terminal Agents"
        hint="The agents a terminal here can open as, and the line each runs in its shell. Left empty, an agent runs the default line."
      >
        <PanelTable>
          {workspace.agents.map((agent) => {
            const { label, icon } = agentLookOf(agent.id)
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
                            onSelect: () => void reset(agent.id),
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
        <NamePrompt
          title={`Edit ${agentLookOf(editing.id).label}`}
          confirmLabel="Save"
          description="The line a terminal opened as this agent runs in its shell. The shell holds brood's brief in $BROOD_BRIEF, and where brood's tools are in $BROOD_MCP_URL and $BROOD_MCP_CONFIG. Leave it empty to run the default."
          size="large"
          fieldLabel="Command"
          mono
          allowEmpty
          initialValue={written(editing.id)}
          placeholder={editing.defaultCommand}
          onSubmit={(command) => write(editing.id, command)}
          onClose={() => setEditing(null)}
        />
      )}
    </Panel>
  )
}
