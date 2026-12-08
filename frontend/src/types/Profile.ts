export interface Profile {
  name: string
  // What the profile is known by everywhere in the app, as #rrggbb.
  color: string
  theme: string
  // Only the lines this profile wrote; an agent missing here runs its default. Saving an empty line puts it back on the default.
  agentCommands: Record<string, string>
}

export const initialOf = (name: string) => name.trim().charAt(0).toUpperCase() || '?'
