'use client'

import { useMemo, useRef } from 'react'
import type { CellAttachments } from '@/types/Notebook'
import { renderNotebookMarkdown } from '@/utils/notebook/Markdown'

interface RenderedMarkdownProps {
  source: string
  attachments: CellAttachments
  // Where an image the markdown links to by path loads from.
  fileImageUrl: (link: string) => string
  onFocus: () => void
}

export function RenderedMarkdown({ source, attachments, fileImageUrl, onFocus }: RenderedMarkdownProps) {
  const latest = useRef({ attachments, fileImageUrl })
  latest.current = { attachments, fileImageUrl }
  const attachmentNames = Object.keys(attachments).join('/')
  // The notebook is parsed afresh on every keystroke, so its attachments are a new object each time even when unchanged.
  const html = useMemo(() => renderNotebookMarkdown(source, latest.current.attachments, latest.current.fileImageUrl), [source, attachmentNames])
  return (
    <div
      tabIndex={0}
      onFocus={(event) => event.target.tagName !== 'A' && onFocus()}
      className="notebook-markdown cursor-text px-4 py-3 focus:outline-none"
      dangerouslySetInnerHTML={{ __html: html }}
    />
  )
}
