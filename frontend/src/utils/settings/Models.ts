import type { ModelHost, ModelRole } from '@/types/Models'

export const HOST_LOOKS: Record<ModelHost, { label: string; keyHint: string }> = {
  openrouter: { label: 'OpenRouter', keyHint: 'sk-or-…' },
  gateway: { label: 'Vercel AI Gateway', keyHint: 'vck_…' },
  custom: { label: 'Other', keyHint: 'A key the base URL takes' },
}

// Each role's words, and the model filled in when its host is changed.
export const ROLES: { role: ModelRole; label: string; hint: string; defaults: Partial<Record<ModelHost, string>> }[] = [
  {
    role: 'decision',
    label: 'Decision Model',
    hint: 'Chooses among what it is offered: which step an automation goes on to, and what an extension asks.',
    defaults: { openrouter: 'typesafe/jev-1.14', gateway: 'typesafe-ai/jev' },
  },
  {
    role: 'reasoning',
    label: 'Reasoning Model',
    hint: 'Writes what an extension asks for, such as new or changed parts.',
    defaults: { openrouter: 'anthropic/claude-sonnet-5.5', gateway: 'anthropic/claude-opus-5' },
  },
]
