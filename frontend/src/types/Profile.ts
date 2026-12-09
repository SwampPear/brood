export interface Profile {
  name: string
  // What the profile is known by everywhere in the app, as #rrggbb.
  color: string
  theme: string
  // Only the lines this profile wrote; an agent missing here runs its default. Saving an empty line puts it back on the default.
  agentCommands: Record<string, string>
  // Days a worktree goes without activity before it is put to sleep; 0 never puts one to sleep on its own.
  sleepAfterDays: number
}

export const initialOf = (name: string) => name.trim().charAt(0).toUpperCase() || '?'
