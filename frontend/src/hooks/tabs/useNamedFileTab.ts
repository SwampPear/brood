'use client'

import type { Refusal } from '@/types/Refusal'
import type { NamedTabKind } from '@/types/Tab'
import { isFileNameTaken } from '@/utils/core/FileNames'
import { useNamedTabs } from './useNamedTabs'

interface NamedFileTabOptions {
  kind: NamedTabKind
  name: string
  savedNames: string[]
  saved: boolean
  renameFile: (from: string, to: string) => Promise<Refusal>
  removeFile: (name: string) => Promise<Refusal>
  drop: () => void
}

// Renames and deletes the file a tab is open on, and a draft with no file only on the page.
export function useNamedFileTab({ kind, name, savedNames, saved, renameFile, removeFile, drop }: NamedFileTabOptions) {
  const namedTabs = useNamedTabs(kind)
  return {
    rename: async (to: string): Promise<Refusal> => {
      const others = [...savedNames, ...namedTabs.names].filter((one) => one !== name)
      if (isFileNameTaken(others, to)) return `${to} is taken.`
      const refusal = saved ? await renameFile(name, to) : null
      if (refusal === null) namedTabs.rename(name, to)
      return refusal
    },
    remove: async (): Promise<Refusal> => {
      const refusal = saved ? await removeFile(name) : null
      if (refusal === null) drop()
      return refusal
    },
  }
}
