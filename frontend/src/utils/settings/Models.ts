import type { ModelChoice, ModelHost, ModelRole, ModelsChange, ModelsSettings } from '@/types/Models'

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

export interface ModelsDraft {
  decision?: ModelChoice
  reasoning?: ModelChoice
  keys: Partial<Record<ModelHost, string>>
  baseUrl?: string
}

export const NO_EDITS: ModelsDraft = { keys: {} }

// What a draft changes of what is saved, or null when that is nothing. A key left empty is one not typed, so it keeps the one there.
export function changeOf(draft: ModelsDraft, saved: ModelsSettings): ModelsChange | null {
  const change: ModelsChange = {}
  for (const { role } of ROLES) {
    const choice = draft[role] && { host: draft[role].host, model: draft[role].model.trim() }
    if (choice && (choice.host !== saved[role].host || choice.model !== saved[role].model)) change[role] = choice
  }
  const keys = Object.entries(draft.keys).filter(([, key]) => key.trim() !== '')
  if (keys.length > 0) change.keys = Object.fromEntries(keys)
  const baseUrl = draft.baseUrl?.trim()
  if (baseUrl !== undefined && baseUrl !== (saved.hosts.find((host) => host.id === 'custom')?.baseUrl ?? '')) change.customBaseUrl = baseUrl
  return Object.keys(change).length > 0 ? change : null
}
