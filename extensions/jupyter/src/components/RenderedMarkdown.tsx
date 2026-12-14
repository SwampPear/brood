import { useEffect, useMemo, useRef } from 'react'
import type { CellAttachments } from '@/types/Notebook'
import { FILE_LINK, renderNotebookMarkdown } from '@/utils/Markdown'

interface RenderedMarkdownProps {
  source: string
  attachments: CellAttachments
  // Where an image the markdown links to by path loads from.
  fileImageUrl: (link: string) => Promise<string>
  onFocus: () => void
}

export function RenderedMarkdown({ source, attachments, fileImageUrl, onFocus }: RenderedMarkdownProps) {
  const body = useRef<HTMLDivElement>(null)
  const latest = useRef({ attachments, fileImageUrl })
  latest.current = { attachments, fileImageUrl }
  const attachmentNames = Object.keys(attachments).join('/')
  // The notebook is parsed afresh on every keystroke, so its attachments are a new object each time even when unchanged.
  const html = useMemo(() => renderNotebookMarkdown(source, latest.current.attachments), [source, attachmentNames])

  useEffect(() => {
    let current = true
    for (const image of body.current?.querySelectorAll<HTMLImageElement>(`img[${FILE_LINK}]`) ?? []) {
      void latest.current.fileImageUrl(image.getAttribute(FILE_LINK) ?? '').then(
        (imageUrl) => current && image.setAttribute('src', imageUrl),
        () => {},
      )
    }
    return () => {
      current = false
    }
  }, [html])

  return (
    <div
      ref={body}
      tabIndex={0}
      onFocus={(event) => event.target.tagName !== 'A' && onFocus()}
      className="notebook-markdown"
      dangerouslySetInnerHTML={{ __html: html }}
    />
  )
}
