import type { TerminalAgentId } from './Terminal'

export interface Profile {
  name: string
  color: string
  theme: string
  terminalAgentCommands: Partial<Record<TerminalAgentId, string>> // Only the lines written over a default.
  nudges: Partial<Record<TerminalAgentId, boolean>> // Only those switched off.
}

// What the daemon holds of the profiles: which is open, and every one there is.
export interface Profiles {
  profile: string | null
  profiles: Profile[]
}
