'use client'

import { useState } from 'react'
import { NamePrompt } from '@/components/core/dialog/NamePrompt'
import { Caption } from '@/components/core/form/Caption'
import { Failure } from '@/components/core/form/Failure'
import { Icon } from '@/components/core/icon/Icon'
import { OptionsMenu } from '@/components/core/menu/OptionsMenu'
import { FormColumn } from '@/components/core/form/FormColumn'
import { terminalAgentLookOf } from '@/components/terminal/TerminalAgentLooks'
import { useRefusableSubmit } from '@/hooks/core/useRefusableSubmit'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { TerminalAgentInfo } from '@/types/Terminal'
import { PanelRow, PanelTable } from './PanelTable'

export function TerminalAgentsPanel() {
  const workspace = useWorkspace()
  const [editing, setEditing] = useState<TerminalAgentInfo | null>(null)
  const resetting = useRefusableSubmit()

  const profile = workspace.profile
  if (!profile) return null
  const written = (id: string) => profile.terminalAgentCommands[id] ?? ''
  const write = (id: string, command: string) => workspace.updateProfile({ terminalAgentCommands: { [id]: command } })
  const nudgesOn = (id: string) => profile.nudges[id] !== false

  return (
    <FormColumn>
      <Caption name="Terminal Agents">
        <PanelTable>
          {workspace.terminalAgents.map((agent) => {
            const { label, icon } = terminalAgentLookOf(agent.id)
            return (
              <PanelRow
                key={agent.id}
                icon={<Icon name={icon} size={18} />}
                label={label}
                hint={written(agent.id) || agent.defaultCommand}
                meta={[!written(agent.id) && 'Default', !nudgesOn(agent.id) && 'Nudges off'].filter(Boolean).join(' · ') || undefined}
                actions={
                  <OptionsMenu
                    label={label}
                    sections={[
                      {
                        actions: [
                          { id: 'edit', label: 'Edit Terminal Agent', icon: 'terminal', onSelect: () => setEditing(agent) },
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
                          {
                            id: 'nudges',
                            label: nudgesOn(agent.id) ? 'Turn Nudges Off' : 'Turn Nudges On',
                            icon: 'bot' as const,
                            onSelect: () => void resetting.run(() => workspace.updateProfile({ nudges: { [agent.id]: !nudgesOn(agent.id) } })),
                          },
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
          title={`Edit ${terminalAgentLookOf(editing.id).label}`}
          confirmLabel="Save"
          size="large"
          fieldLabel="Command"
          fieldLabelHidden
          mono
          allowEmpty
          initialValue={written(editing.id) || editing.defaultCommand}
          placeholder={editing.defaultCommand}
          onSubmit={(command) => write(editing.id, command === editing.defaultCommand ? '' : command)}
          onClose={() => setEditing(null)}
        />
      )}
    </FormColumn>
  )
}
