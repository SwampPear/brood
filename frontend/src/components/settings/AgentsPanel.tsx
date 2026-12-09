'use client'

import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Failure } from '@/components/core/form/Failure'
import { Icon } from '@/components/core/icon/Icon'
import { OptionsMenu } from '@/components/core/menu/OptionsMenu'
import { agentLookOf } from '@/components/terminal/AgentLooks'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { AgentInfo } from '@/types/Agent'
import { Caption, Panel } from './Layout'
import { PanelRow, PanelTable } from './PanelTable'

export function AgentsPanel() {
  const workspace = useWorkspace()
  const [editing, setEditing] = useState<AgentInfo | null>(null)
  const resetting = useRefusableSubmit()

  const profile = workspace.profile
  if (!profile) return null
  const written = (id: string) => profile.agentCommands[id] ?? ''
  const write = (id: string, command: string) => workspace.updateProfile({ agentCommands: { [id]: command } })

  return (
    <Panel>
      <Caption name="Terminal Agents" hint="Edit terminal agent configurations.">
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
                  <OptionsMenu
                    label={label}
                    sections={[
                      {
                        actions: [
                          { id: 'edit', label: 'Edit Agent', icon: 'terminal', onSelect: () => setEditing(agent) },
                          ...(written(agent.id)
                            ? [
                                {
                                  id: 'default',
                                  label: 'Reset to Default',
                                  icon: 'rotate-ccw' as const,
                                  onSelect: () => void resetting.run(() => write(agent.id, '')),
                                },
                              ]
                            : []),
                        ],
                      },
                    ]}
                  />
                }
              />
            )
          })}
        </PanelTable>
      </Caption>
      <Failure message={resetting.refusal} />

      {editing && (
        <NamePrompt
          title={`Edit ${agentLookOf(editing.id).label}`}
          confirmLabel="Save"
          description="The line a terminal opened as this agent runs in its shell. The shell holds brood's brief in $BROOD_BRIEF, and where brood's tools are in $BROOD_MCP_URL and $BROOD_MCP_CONFIG. Leave it empty to run the default."
          size="large"
          fieldLabel="Command"
          mono
          allowEmpty
          initialValue={written(editing.id) || editing.defaultCommand}
          placeholder={editing.defaultCommand}
          onSubmit={(command) => write(editing.id, command === editing.defaultCommand ? '' : command)}
          onClose={() => setEditing(null)}
        />
      )}
    </Panel>
  )
}
