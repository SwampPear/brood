export interface Profile {
  name: string
  // What the profile is known by everywhere in the app, as #rrggbb.
  color: string
  theme: string
  // Only the lines this profile wrote; an agent missing here runs its default. Saving an empty line puts it back on the default.
  terminalAgentCommands: Record<string, string>
  // Only the agents this profile switched nudges off for, each as false; every other agent is nudged.
  nudges: Record<string, boolean>
  // Days a worktree goes without activity before it is put to sleep; 0 never puts one to sleep on its own.
  sleepAfterDays: number
}

export type ProfileChanges = Partial<Profile>

export const initialOf = (name: string) => name.trim().charAt(0).toUpperCase() || '?'
