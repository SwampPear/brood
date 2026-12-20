// @ts-expect-error brood serves its SDK at this address; it is no file of this package.
import { brood as served } from '/extensions.js'
import type { ChartSettings } from '@/types/Settings'
import type { Theme } from '@/types/Theme'

export interface BroodFile {
  root: string
  path: string
  text: string
}

interface Brood {
  context: () => Promise<Theme>
  onTheme: (handler: (theme: Theme) => void) => () => void
  settings: { read: () => Promise<ChartSettings> }
  file: {
    read: () => Promise<BroodFile>
    write: (text: string) => Promise<void>
    onChange: (handler: (change: { text: string }) => void) => () => void
  }
}

export const brood = served as Brood
