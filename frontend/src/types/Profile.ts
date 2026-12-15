export interface Profile {
  name: string
  color: string
  theme: string
}

// What the daemon holds of the profiles: which is open, and every one there is.
export interface Profiles {
  profile: string | null
  profiles: Profile[]
}
