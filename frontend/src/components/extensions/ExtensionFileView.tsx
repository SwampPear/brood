'use client'

import { useEffect, useRef } from 'react'
import { useExtensionBridge } from '@/hooks/extensions/useExtensionBridge'
import type { Theme } from '@/types/Theme'
import { apiUrl } from '@/utils/core/Api'
import { basename } from '@/utils/core/Path'
import { paintOf } from '@/utils/extensions/ExtensionMethods'
import type { FileHandling } from '@/utils/extensions/FileHandlers'

interface ExtensionFileViewProps extends FileHandling {
  root: string
  path: string
  text: string
  onChange: (text: string) => void
  theme: Theme
}

// The file's text stays the tab's own: the page is handed it, hands back what is changed, and is told of a text it does not hold, which is one written on disk.
export function ExtensionFileView({ extension, handler, root, path, text, onChange, theme }: ExtensionFileViewProps) {
  const pageHolds = useRef<string | null>(null)
  const { frameRef, postEvent } = useExtensionBridge({
    extension,
    theme,
    file: {
      root,
      path,
      read: () => (pageHolds.current = text),
      write: (next) => {
        pageHolds.current = next
        onChange(next)
      },
    },
  })

  useEffect(() => {
    if (pageHolds.current === null || pageHolds.current === text) return
    pageHolds.current = text
    postEvent('file', { text })
  }, [text, postEvent])

  // The profile can be read after the page is up, and its theme can be changed while it is.
  useEffect(() => postEvent('theme', paintOf(theme)), [theme, postEvent])

  return (
    <iframe
      ref={frameRef}
      sandbox="allow-scripts"
      title={basename(path)}
      src={apiUrl(`/extensions/${extension.name}/${handler.entry}`)}
      className="block size-full border-0"
    />
  )
}
