'use client'

import { useEffect, useRef } from 'react'
import { broodApi } from '@/api/BroodApi'
import { useExtensionBridge } from '@/hooks/extensions/useExtensionBridge'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRef } from '@/types/Doc'
import type { FileHandling } from '@/utils/extensions/FileHandlers'
import { basename } from '@/utils/core/Path'

interface ExtensionFileViewProps extends DocRef, FileHandling {
  project: string
  text: string
  onChange: (text: string) => void
}

// The file's text stays the tab's own: the page is handed it, hands back what is typed, and is told of a text it does not hold, which is one written on disk.
export function ExtensionFileView({ extension, handler, project, root, path, text, onChange }: ExtensionFileViewProps) {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const frame = useRef<HTMLIFrameElement>(null)
  const latest = useRef({ text, onChange })
  latest.current = { text, onChange }
  const pageHolds = useRef<string | null>(null)

  const postEvent = useExtensionBridge(frame, extension.permissions, {
    project,
    root,
    theme: workspace.theme.scheme,
    colors: workspace.theme.colors,
    extension: extension.name,
    view: handler.entry,
    api: broodApi,
    openDoc: tabs.openDoc,
    file: {
      path,
      read: () => (pageHolds.current = latest.current.text),
      write: (next) => {
        pageHolds.current = next
        latest.current.onChange(next)
      },
    },
  })

  useEffect(() => {
    if (pageHolds.current === null || pageHolds.current === text) return
    pageHolds.current = text
    postEvent('file', { text })
  }, [text])

  return (
    <iframe
      ref={frame}
      sandbox="allow-scripts"
      title={basename(path)}
      src={broodApi.extensionFileUrl(extension, handler.entry)}
      className="min-h-0 w-full flex-1 border-0"
    />
  )
}
