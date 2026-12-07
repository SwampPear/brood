export interface Profile {
  name: string
  // What the profile is known by everywhere in the app, as #rrggbb.
  color: string
  theme: string
}

export const initialOf = (name: string) => name.trim().charAt(0).toUpperCase() || '?'
