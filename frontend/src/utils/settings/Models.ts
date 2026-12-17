import type { ModelHost, ModelRole } from '@/types/Models'

export const HOST_LOOKS: Record<ModelHost, { label: string; keyHint: string }> = {
  openrouter: { label: 'OpenRouter', keyHint: 'sk-or-…' },
  gateway: { label: 'Vercel AI Gateway', keyHint: 'vck_…' },
  custom: { label: 'Other', keyHint: 'Your API key for this host' },
}

// Each role's words, and the model filled in when its host is changed.
export const ROLES: { role: ModelRole; label: string; hint: string; defaults: Partial<Record<ModelHost, string>> }[] = [
  {
    role: 'decision',
    label: 'Decision Model',
    hint: 'Makes quick choices, such as which step an automation runs next or which option an extension picks.',
    defaults: { openrouter: 'typesafe/jev-1.14', gateway: 'typesafe-ai/jev' },
  },
  {
    role: 'reasoning',
    label: 'Reasoning Model',
    hint: 'Does the heavier work extensions ask for, such as writing new content or changing existing content.',
    defaults: { openrouter: 'anthropic/claude-sonnet-5.5', gateway: 'anthropic/claude-opus-5' },
  },
]
