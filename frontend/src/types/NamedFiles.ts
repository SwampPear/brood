import type { IconName } from '@/components/icon/Icon'

// A kind of thing a project keeps as markdown files directly in a folder of its notes, each named for its file.
export interface NamedFiles {
  folder: string
  label: string // What they are called together, as the sidebar heads them.
  newLabel: string
  deleteLabel: string
  noun: string // One of them, with its article.
  icon: IconName
  newText: string // What a new one's file holds.
}
