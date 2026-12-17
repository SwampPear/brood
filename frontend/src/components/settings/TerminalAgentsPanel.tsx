'use client'

import { useState } from 'react'
import { OptionsMenu } from '@/components/core/OptionsMenu'
import { TextPrompt } from '@/components/dialog/TextPrompt'
import { Failure } from '@/components/form/Failure'
import { Switch } from '@/components/form/Switch'
import { useAttempt } from '@/hooks/core/useAttempt'
import { useJson } from '@/hooks/core/useJson'
import { useProfiles } from '@/hooks/profile/useProfiles'
import type { Profile } from '@/types/Profile'
import type { TerminalAgent, TerminalAgentId } from '@/types/Terminal'
import { menuOf, section } from '@/utils/core/Menus'
import { TERMINAL_AGENT_LOOKS } from '@/utils/terminal/TerminalAgents'
import { PanelRow, PanelTable } from './PanelTable'

// The line each terminal agent is opened on, and whether brood types into it when it has mail.
export function TerminalAgentsPanel({ profile }: { profile: Profile }) {
  const { data: agents, error } = useJson<TerminalAgent[]>('/api/terminal-agents', ['resync'])
  const profiles = useProfiles()
  const change = useAttempt()
  const [editing, setEditing] = useState<TerminalAgent | null>(null)
  const writeCommand = (id: TerminalAgentId, command: string) => profiles.update(profile.name, { terminalAgentCommands: { [id]: command } })

  return (
    <>
      <p className="m-0 text-fg/60">
        The command that starts each agent when you open it in a terminal. With Nudges on, brood posts a notice in an agent’s terminal when another
        agent sends it a message.
      </p>
      <Failure message={error} />
      {agents && (
        <PanelTable label="Terminal Agents">
          {agents.map((agent) => {
            const { label, icon } = TERMINAL_AGENT_LOOKS[agent.id]
            const written = profile.terminalAgentCommands[agent.id]
            return (
              <PanelRow
                key={agent.id}
                icon={icon}
                label={label}
                hint={written ?? agent.defaultCommand}
                meta={written ? undefined : 'Default'}
                actions={
                  <>
                    <Switch
                      label="Nudges"
                      checked={profile.nudges[agent.id] ?? true}
                      disabled={change.busy}
                      onChange={(on) => void change.attempt(() => profiles.update(profile.name, { nudges: { [agent.id]: on } }))}
                    />
                    <OptionsMenu
                      label={`Options for ${label}`}
                      sections={menuOf(
                        section(
                          { id: 'edit', label: 'Edit Command', icon: 'terminal', onSelect: () => setEditing(agent) },
                          written !== undefined && {
                            id: 'reset',
                            label: 'Reset to Default',
                            icon: 'rotate-ccw',
                            onSelect: () => void change.attempt(() => writeCommand(agent.id, '')),
                          },
                        ),
                      )}
                    />
                  </>
                }
              />
            )
          })}
        </PanelTable>
      )}
      <Failure message={change.failure} />
      {editing && (
        <TextPrompt
          title={`Edit ${TERMINAL_AGENT_LOOKS[editing.id].label}`}
          description="Leave it empty to use the default command."
          label="Command"
          confirmLabel="Save"
          initialValue={profile.terminalAgentCommands[editing.id] ?? editing.defaultCommand}
          placeholder={editing.defaultCommand}
          optional
          wide
          onSubmit={(command) => writeCommand(editing.id, command)}
          onClose={() => setEditing(null)}
        />
      )}
    </>
  )
}
