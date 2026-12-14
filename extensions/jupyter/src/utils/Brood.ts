// @ts-expect-error brood serves its SDK at this address; it is no file of this package.
import { brood as served } from '/extensions.js'
import type { NotebookSettings } from '@/types/Settings'
import type { Theme } from '@/types/Theme'

export interface BroodContext extends Theme {
  project: string
  root?: string
  extension: string
  view: string
}

export interface BroodFile {
  root: string
  path: string
  text: string
}

interface Brood {
  context: () => Promise<BroodContext>
  // brood fills in each setting brood.json declares, with its default until the person changes it.
  settings: { read: () => Promise<NotebookSettings> }
  file: {
    read: () => Promise<BroodFile>
    write: (text: string) => Promise<void>
    imageUrl: (link: string) => Promise<string>
    onChange: (handler: (change: { text: string }) => void) => Promise<() => void>
  }
}

export const brood = served as Brood
