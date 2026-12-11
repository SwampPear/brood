'use client'

import DOMPurify from 'dompurify'
import { Marked } from 'marked'
import { useMemo, useRef } from 'react'
import type { CellAttachments } from '@/types/Notebook'
import { textOf } from '@/utils/notebook/Notebook'

let purifier: ReturnType<typeof DOMPurify> | null = null
let imageSourceOf: (source: string) => string = (source) => source

// A purifier of the notebook's own, so its hooks touch no other sanitizing. DOMPurify needs a browser, so it is made on first use. Images are rewritten here rather than in marked so that a raw <img> in the markdown is found too.
function notebookPurifier(): ReturnType<typeof DOMPurify> {
  if (purifier) return purifier
  purifier = DOMPurify(window)
  purifier.addHook('afterSanitizeAttributes', (node) => {
    // A link would otherwise take the whole app away from the notebook.
    if (node.tagName === 'A') {
      node.setAttribute('target', '_blank')
      node.setAttribute('rel', 'noopener noreferrer')
    }
    const source = node.tagName === 'IMG' ? node.getAttribute('src') : null
    if (source) node.setAttribute('src', imageSourceOf(source))
  })
  return purifier
}

// An image a cell carries inside the notebook is named attachment:<name>, and stored as base64 by type.
function attachmentUrl(name: string, attachments: CellAttachments): string | null {
  const [type, data] = Object.entries(attachments[name] ?? {})[0] ?? []
  return type ? `data:${type};base64,${textOf(data).replace(/\s/g, '')}` : null
}

// Markdown cells are untrusted and render inside the app's own page, so beyond scripts nothing may restyle it, cover it or ask for input.
const SANITIZE = { FORBID_TAGS: ['style', 'form', 'input', 'button', 'textarea', 'select'], FORBID_ATTR: ['style'] }

function renderMarkdown(source: string, attachments: CellAttachments, fileImageUrl: (link: string) => string): string {
  imageSourceOf = (link) =>
    link.startsWith('attachment:') ? (attachmentUrl(link.slice('attachment:'.length), attachments) ?? link) : fileImageUrl(link)
  return notebookPurifier().sanitize(new Marked({ gfm: true }).parse(source, { async: false }), SANITIZE)
}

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
  const html = useMemo(() => renderMarkdown(source, latest.current.attachments, latest.current.fileImageUrl), [source, attachmentNames])
  return (
    <div
      tabIndex={0}
      onFocus={(event) => event.target.tagName !== 'A' && onFocus()}
      className="notebook-markdown cursor-text px-4 py-3 focus:outline-none"
      dangerouslySetInnerHTML={{ __html: html }}
    />
  )
}
