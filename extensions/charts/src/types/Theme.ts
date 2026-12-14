// The theme brood is shown in, as brood.context() answers it: its scheme and its colours by slot, such as sand-50 and ink.
export interface Theme {
  theme: 'light' | 'dark'
  colors: Record<string, string>
}
