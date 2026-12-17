import { useEffect, useMemo, useRef, useState } from 'react'
import type { NotebookOutput } from '@/types/Notebook'
import { textOf } from '@/utils/Notebook'
import { AnsiText } from './AnsiText'

// The richest of an output's types the notebook can show, in the order Jupyter prefers them.
const SHOWN_TYPES = ['text/html', 'image/svg+xml', 'image/png', 'image/jpeg', 'text/plain'] as const

const HTML_FRAME_STYLE = '<style>body{margin:0;padding:8px 12px;font:13px/1.5 system-ui,sans-serif;color:#222}</style>'

const SIZER = 'new ResizeObserver(() => parent.postMessage({ height: document.documentElement.scrollHeight }, "*")).observe(document.documentElement)'

// Notebook output is untrusted. The one script the frame may run is the one that tells the page its height, named by a nonce the output cannot know; every other script, and every handler written on a tag, is refused.
function htmlFrameOf(html: string): string {
  const nonce = crypto.randomUUID()
  const policy = `<meta http-equiv="Content-Security-Policy" content="script-src 'nonce-${nonce}'">`
  return `${policy}${HTML_FRAME_STYLE}<script nonce="${nonce}">${SIZER}</script>${html}`
}

export function CellOutput({ output }: { output: NotebookOutput }) {
  if (output.output_type === 'stream') return <AnsiText text={textOf(output.text)} failed={output.name === 'stderr'} />
  if (output.output_type === 'error') return <AnsiText text={(output.traceback ?? [`${output.ename}: ${output.evalue}`]).join('\n')} failed />

  const data = (output.data ?? {}) as Record<string, string | string[]>
  const type = SHOWN_TYPES.find((one) => one in data)
  if (type === undefined) return <p className="output-unshown">An output of type {Object.keys(data).join(', ') || 'none'}, not shown.</p>

  const value = textOf(data[type])
  const alt = textOf(data['text/plain']) || 'Output image'
  if (type === 'text/html') return <HtmlOutput html={value} />
  if (type === 'image/svg+xml')
    return <img className="output-image output-image-drawn" alt={alt} src={`data:image/svg+xml;charset=utf-8,${encodeURIComponent(value)}`} />
  if (type === 'image/png' || type === 'image/jpeg')
    return <img className="output-image" alt={alt} src={`data:${type};base64,${value.replace(/\s/g, '')}`} />
  return <AnsiText text={value} />
}

function HtmlOutput({ html }: { html: string }) {
  const frame = useRef<HTMLIFrameElement>(null)
  const [height, setHeight] = useState(0)
  const framed = useMemo(() => htmlFrameOf(html), [html])

  useEffect(() => {
    const onMessage = (event: MessageEvent) => {
      if (event.source === frame.current?.contentWindow && typeof event.data?.height === 'number') setHeight(event.data.height)
    }
    window.addEventListener('message', onMessage)
    return () => window.removeEventListener('message', onMessage)
  }, [])

  return <iframe ref={frame} title="HTML output" sandbox="allow-scripts" srcDoc={framed} style={{ height }} className="output-frame" />
}
