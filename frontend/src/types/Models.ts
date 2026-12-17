export type ModelHost = 'openrouter' | 'gateway' | 'custom'

export type ModelRole = 'decision' | 'reasoning'

export interface ModelChoice {
  host: ModelHost
  model: string // Its id there.
}

export interface HostSettings {
  id: ModelHost
  hasKey: boolean // All a page is told of a key.
  baseUrl?: string // The Other host's, empty until one is set.
}

export interface ModelsSettings {
  hosts: HostSettings[]
  decision: ModelChoice
  reasoning: ModelChoice
}

// Only what changes: a key given empty removes that host's key.
export interface ModelsChange {
  decision?: ModelChoice
  reasoning?: ModelChoice
  keys?: Partial<Record<ModelHost, string>>
  customBaseUrl?: string
}
