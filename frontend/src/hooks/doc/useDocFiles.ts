'use client'

import { flushOpenDoc, flushOpenDocsIn } from '@/hooks/doc/useDocText'
import { useTabs } from '@/hooks/tabs/useTabs'
import { deleteDoc, deleteFolder, moveDoc } from '@/utils/doc/Docs'
import { docTab } from '@/utils/tabs/Tabs'

// Moving and deleting a file, and deleting a folder: what was just typed in a tab is saved first, and the tab goes with its file.
export function useDocFiles() {
  const tabs = useTabs()
  return {
    async move(root: string, from: string, to: string) {
      await flushOpenDoc(root, from)
      await moveDoc(root, from, to)
      tabs.fileMoved(root, from, to)
    },
    async remove(root: string, path: string) {
      await flushOpenDoc(root, path)
      await deleteDoc(root, path)
      tabs.close([docTab(root, path)])
    },
    async removeFolder(root: string, path: string) {
      await flushOpenDocsIn(root, path)
      await deleteFolder(root, path)
      tabs.folderDeleted(root, path)
    },
  }
}
