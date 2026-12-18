'use client'

import { useAttempt } from '@/hooks/core/useAttempt'
import { useTree } from '@/hooks/explorer/useTree'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { NamedFiles } from '@/types/NamedFiles'
import { PROJECT_ROOT } from '@/types/Tree'
import { joinPath } from '@/utils/core/Path'
import { createDoc } from '@/utils/doc/Docs'
import { entriesAt, namedTreeOf, untitledName } from '@/utils/explorer/NamedFiles'
import { displayName } from '@/utils/file/Files'

// Makes a new agent or automation in a folder of its kind's, named Untitled or the first such name free, and opens it. `onMade` is told the folder.
export function useNewNamedFile(kind: NamedFiles, onMade: (folder: string) => void = () => {}) {
  const { roots } = useTree()
  const tabs = useTabs()
  const making = useAttempt()
  return {
    busy: making.busy,
    failure: making.failure,
    make: (folder: string = kind.folder) =>
      void making.attempt(async () => {
        const name = untitledName(entriesAt(namedTreeOf(kind, roots), folder).map((entry) => displayName(entry.name)))
        const path = joinPath(folder, `${name}.md`)
        await createDoc(PROJECT_ROOT, path, kind.newText)
        onMade(folder)
        tabs.openFile(PROJECT_ROOT, path)
      }),
  }
}
