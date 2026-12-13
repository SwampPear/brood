import DOMPurify from 'dompurify'
import { Marked } from 'marked'
import type { CellAttachments } from '@/types/Notebook'
import { textOf } from '@/utils/Notebook'

// Markdown cells are untrusted and render inside the notebook's own page, so beyond scripts nothing may restyle it, cover it or ask for input.
const SANITIZE = { FORBID_TAGS: ['style', 'form', 'input', 'button', 'textarea', 'select'], FORBID_ATTR: ['style'] }

// An image a cell carries inside the notebook is named attachment:<name>, and stored as base64 by type.
function attachmentUrl(name: string, attachments: CellAttachments): string | null {
  const [type, data] = Object.entries(attachments[name] ?? {})[0] ?? []
  return type ? `data:${type};base64,${textOf(data).replace(/\s/g, '')}` : null
}

export const FILE_LINK = 'data-file-link'

// Images are rewritten after sanitizing rather than in marked so that a raw <img> in the markdown is found too. A template's content is inert, so no image loads at its raw src before the rewrite. An image linked by path is left with no src and its link in data-file-link, for brood to load.
export function renderNotebookMarkdown(source: string, attachments: CellAttachments): string {
  const template = document.createElement('template')
  template.innerHTML = DOMPurify.sanitize(new Marked({ gfm: true }).parse(source, { async: false }), SANITIZE)
  const rendered = template.content
  // A link would otherwise take the page away from the notebook.
  for (const link of rendered.querySelectorAll('a')) {
    link.setAttribute('target', '_blank')
    link.setAttribute('rel', 'noopener noreferrer')
  }
  for (const image of rendered.querySelectorAll('img')) {
    const link = image.getAttribute('src')
    if (!link) continue
    const attached = link.startsWith('attachment:') ? (attachmentUrl(link.slice('attachment:'.length), attachments) ?? link) : null
    if (attached !== null) image.setAttribute('src', attached)
    else {
      image.removeAttribute('src')
      image.setAttribute(FILE_LINK, link)
    }
  }
  return template.innerHTML
}
