'use client'

import { flushOpenDoc } from '@/hooks/doc/useDocText'
import { useTabs } from '@/hooks/tabs/useTabs'
import { deleteDoc, deleteFolder, moveDoc } from '@/utils/doc/Docs'
import type { TabOf } from '@/types/Tab'
import { docTab } from '@/utils/tabs/Tabs'

// Moving and deleting a file or a folder: what was just typed in its tabs is saved first, and the tabs go with it.
export function useDocFiles() {
  const tabs = useTabs()
  const docsIn = (root: string, folder: string) =>
    tabs.allTabs.filter((tab): tab is TabOf<'doc'> => tab.kind === 'doc' && tab.root === root && tab.path.startsWith(`${folder}/`))
  return {
    async move(root: string, from: string, to: string) {
      await flushOpenDoc(root, from)
      await moveDoc(root, from, to)
      tabs.fileMoved(root, from, to)
    },
    async moveFolder(root: string, from: string, to: string) {
      const docs = docsIn(root, from)
      await Promise.all(docs.map((tab) => flushOpenDoc(root, tab.path)))
      await moveDoc(root, from, to)
      for (const tab of docs) tabs.fileMoved(root, tab.path, `${to}${tab.path.slice(from.length)}`)
    },
    async remove(root: string, path: string) {
      await flushOpenDoc(root, path)
      await deleteDoc(root, path)
      tabs.close([docTab(root, path)])
    },
    async removeFolder(root: string, path: string) {
      const docs = docsIn(root, path)
      await Promise.all(docs.map((tab) => flushOpenDoc(root, tab.path)))
      await deleteFolder(root, path)
      tabs.close(docs)
    },
  }
}
