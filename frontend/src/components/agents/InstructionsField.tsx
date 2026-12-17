'use client'

import { Field } from '@/components/form/Field'
import { Select } from '@/components/form/Select'
import { TextArea } from '@/components/form/TextArea'
import { useJson } from '@/hooks/core/useJson'
import type { TerminalAgent } from '@/types/Terminal'
import { asDecision, DECISION, readAgentText, withInstructions, withModel, withTerminalAgent } from '@/utils/agents/AgentFile'
import { TERMINAL_AGENT_IDS, TERMINAL_AGENT_LOOKS } from '@/utils/terminal/TerminalAgents'

// A decision is picked where a terminal agent is, since the decision model answers it in place of one.
const RUNNER_OPTIONS = [
  ...TERMINAL_AGENT_IDS.map((id) => ({ value: id as string, ...TERMINAL_AGENT_LOOKS[id] })),
  { value: DECISION, label: 'Decision Model', icon: 'branch' as const },
]

interface InstructionsFieldProps {
  text: string // The agent's whole file.
  onChange: (text: string) => void
}

// What an agent is told, and at its foot what runs it.
export function InstructionsField({ text, onChange }: InstructionsFieldProps) {
  const { data } = useJson<TerminalAgent[]>('/api/terminal-agents', ['resync'])
  const { isDecision, terminalAgent, model, instructions } = readAgentText(text)
  const offered = data?.find((one) => one.id === terminalAgent)?.models ?? []
  const models = model === '' || offered.includes(model) ? offered : [...offered, model] // A file can name one that is not offered.
  const runner = isDecision ? DECISION : terminalAgent
  return (
    <Field label="Instructions">
      <TextArea
        tall
        label="Instructions"
        value={instructions}
        onChange={(next) => onChange(withInstructions(text, next))}
        placeholder={
          isDecision
            ? 'How to choose among the steps after this one, and which of them each part of what it is handed is for.'
            : 'What the terminal agent should do when this runs.'
        }
        footer={
          <>
            <Select
              label="Terminal Agent"
              value={runner}
              options={RUNNER_OPTIONS}
              onChange={(next) => next !== runner && onChange(next === DECISION ? asDecision(text) : withTerminalAgent(text, next))}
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
