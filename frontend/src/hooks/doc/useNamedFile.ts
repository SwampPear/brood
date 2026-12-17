'use client'

import { useDocText } from '@/hooks/doc/useDocText'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { NamedFiles } from '@/types/NamedFiles'
import { PROJECT_ROOT } from '@/types/Tree'
import { deleteDoc, moveDoc } from '@/utils/doc/Docs'
import { namedPathOf } from '@/utils/explorer/NamedFiles'
import { docTab } from '@/utils/tabs/Tabs'

// The file behind the page of an agent or an automation. What was just typed is saved before the file is renamed or deleted, and its tab goes with it.
export function useNamedFile(kind: NamedFiles, name: string, shown: boolean) {
  const path = namedPathOf(kind, name)
  const doc = useDocText(PROJECT_ROOT, path, shown)
  const tabs = useTabs()
  return {
    path,
    doc,
    async rename(to: string) {
      const target = namedPathOf(kind, to)
      await doc.flush()
      await moveDoc(PROJECT_ROOT, path, target)
      tabs.fileMoved(PROJECT_ROOT, path, target)
    },
    async remove() {
      await doc.flush()
      await deleteDoc(PROJECT_ROOT, path)
      tabs.close([docTab(PROJECT_ROOT, path)])
    },
  }
}
