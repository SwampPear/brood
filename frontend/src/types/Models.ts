export type ModelHost = 'openrouter' | 'gateway' | 'custom'

export type ModelRole = 'decision' | 'reasoning'

export interface ModelChoice {
  host: ModelHost
  model: string
}

// What the person sees of a host: never its key, only whether one is saved.
export interface HostSettings {
  id: ModelHost
  hasKey: boolean
  baseUrl?: string
}

export interface ModelsSettings {
  hosts: HostSettings[]
  decision: ModelChoice
  reasoning: ModelChoice
}

// Only what changes: a key given empty removes that host's key.
export interface ModelsSettingsChange {
  decision?: ModelChoice
  reasoning?: ModelChoice
  keys?: Partial<Record<ModelHost, string>>
  customBaseUrl?: string
}

export interface GenerateRequest {
  instructions: string
  state?: unknown
  schema: object
}
