import type { ModelHost } from '@/types/Models'

export const HOSTS: { id: ModelHost; label: string; keyHint: string }[] = [
  { id: 'openrouter', label: 'OpenRouter', keyHint: 'sk-or-…' },
  { id: 'gateway', label: 'Vercel AI Gateway', keyHint: 'vck_…' },
  { id: 'custom', label: 'Other', keyHint: 'A key the base URL takes' },
]

export const hostLabelOf = (id: ModelHost) => HOSTS.find((host) => host.id === id)?.label ?? id

export const DECISION_DEFAULTS: Partial<Record<ModelHost, string>> = { openrouter: 'typesafe/jev-1.14', gateway: 'typesafe-ai/jev' }

export const REASONING_DEFAULTS: Partial<Record<ModelHost, string>> = {
  openrouter: 'anthropic/claude-sonnet-5.5',
  gateway: 'anthropic/claude-opus-5',
}
