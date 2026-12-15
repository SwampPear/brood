'use client'

import { Failure } from '@/components/form/Failure'
import { TextField } from '@/components/form/TextField'
import { Icon } from '@/components/icon/Icon'
import { useJson } from '@/hooks/core/useJson'
import type { TerminalAgent, TerminalAgentId } from '@/types/Terminal'
import { TERMINAL_AGENT_LOOKS } from '@/utils/terminal/TerminalAgents'

interface TerminalAgentsFieldProps {
  commands: Partial<Record<TerminalAgentId, string>> // The lines written over the defaults.
  nudges: Partial<Record<TerminalAgentId, boolean>> // On for an agent it leaves out.
  onCommand: (id: TerminalAgentId, command: string) => void
  onNudges: (id: TerminalAgentId, on: boolean) => void
}

// The line each terminal agent is opened on, and whether brood types into it when it has mail.
export function TerminalAgentsField({ commands, nudges, onCommand, onNudges }: TerminalAgentsFieldProps) {
  const { data: agents, error } = useJson<TerminalAgent[]>('/api/terminal-agents', ['resync'])
  return (
    <section className="flex flex-col gap-4" aria-label="Terminal Agents">
      <h2 className="m-0 text-xs font-semibold text-fg">Terminal Agents</h2>
      <p className="m-0 text-fg/60">The line a terminal runs to open each agent. Clear one to go back to its default.</p>
      <Failure message={error} />
      {(agents ?? []).map(({ id, defaultCommand }) => {
        const { label, icon } = TERMINAL_AGENT_LOOKS[id]
        return (
          <div key={id} className="flex items-start gap-3">
            <Icon name={icon} size={16} className="mt-0.5 shrink-0" />
            <div className="flex min-w-0 flex-1 flex-col gap-2">
              <TextField
                label={label}
                value={commands[id] ?? defaultCommand}
                onChange={(command) => onCommand(id, command)}
                placeholder={defaultCommand}
                autoFocus={false}
                mono
                optional
              />
              <label className="flex w-fit items-center gap-2 text-fg/70">
                <input
                  type="checkbox"
                  className="m-0 accent-accent"
                  aria-label={`Nudge ${label}`}
                  checked={nudges[id] ?? true}
                  onChange={(event) => onNudges(id, event.target.checked)}
                />
                Type into its terminal when it has mail
              </label>
            </div>
          </div>
        )
      })}
    </section>
  )
}
