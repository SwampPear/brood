'use client'

import { flushOpenDoc } from '@/hooks/doc/useDocText'
import { useTabs } from '@/hooks/tabs/useTabs'
import { deleteDoc, deleteFolder, moveDoc } from '@/utils/doc/Docs'
import type { TabOf } from '@/types/Tab'
import { docTab } from '@/utils/tabs/Tabs'

// Moving and deleting a file: what was just typed in its tab is saved first, and the tab goes with it.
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
      const docs = tabs.allTabs.filter((tab): tab is TabOf<'doc'> => tab.kind === 'doc' && tab.root === root && tab.path.startsWith(`${path}/`))
      await Promise.all(docs.map((tab) => flushOpenDoc(root, tab.path)))
      await deleteFolder(root, path)
      tabs.close(docs)
    },
  }
}
