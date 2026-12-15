'use client'

import { Field } from '@/components/form/Field'
import { Select } from '@/components/form/Select'
import { TextArea } from '@/components/form/TextArea'
import { useJson } from '@/hooks/core/useJson'
import type { TerminalAgent } from '@/types/Terminal'
import { readAgentText, withInstructions, withModel, withTerminalAgent } from '@/utils/agents/AgentFile'
import { TERMINAL_AGENT_IDS, TERMINAL_AGENT_LOOKS } from '@/utils/terminal/TerminalAgents'

const TERMINAL_AGENT_OPTIONS = TERMINAL_AGENT_IDS.map((id) => ({ value: id, ...TERMINAL_AGENT_LOOKS[id] }))

interface InstructionsFieldProps {
  text: string // The agent's whole file.
  onChange: (text: string) => void
}

// What an agent is told, and at its foot what runs it.
export function InstructionsField({ text, onChange }: InstructionsFieldProps) {
  const { data } = useJson<TerminalAgent[]>('/api/terminal-agents', ['resync'])
  const { terminalAgent, model, instructions } = readAgentText(text)
  const offered = data?.find((one) => one.id === terminalAgent)?.models ?? []
  const models = model === '' || offered.includes(model) ? offered : [...offered, model] // A file can name one that is not offered.
  return (
    <Field label="Instructions">
      <TextArea
        tall
        label="Instructions"
        value={instructions}
        onChange={(next) => onChange(withInstructions(text, next))}
        placeholder="What the terminal agent should do when this runs."
        footer={
          <>
            <Select
              label="Terminal Agent"
              value={terminalAgent}
              options={TERMINAL_AGENT_OPTIONS}
              onChange={(next) => next !== terminalAgent && onChange(withTerminalAgent(text, next))}
            />
            {models.length > 0 && (
              <Select
                label="Model"
                value={model}
                options={[{ value: '', label: 'Default' }, ...models.map((one) => ({ value: one, label: one }))]}
                onChange={(next) => onChange(withModel(text, next))}
              />
            )}
          </>
        }
      />
    </Field>
  )
}
