'use client'

import { useRef, useState } from 'react'
import type { NotebookOutput } from '@/types/Notebook'
import { textOf } from '@/utils/notebook/Notebook'
import { AnsiText } from './AnsiText'

// The richest of an output's types brood can show, in the order Jupyter prefers them.
const SHOWN_TYPES = ['text/html', 'image/svg+xml', 'image/png', 'image/jpeg', 'text/plain'] as const

const HTML_FRAME_STYLE = '<style>body{margin:0;padding:8px 12px;font:13px/1.5 system-ui,sans-serif;color:#222}</style>'

export function CellOutput({ output }: { output: NotebookOutput }) {
  if (output.output_type === 'stream') return <AnsiText text={textOf(output.text)} className={output.name === 'stderr' ? 'bg-danger/5' : undefined} />
  if (output.output_type === 'error')
    return <AnsiText text={(output.traceback ?? [`${output.ename}: ${output.evalue}`]).join('\n')} className="bg-danger/5" />

  const data = (output.data ?? {}) as Record<string, string | string[]>
  const type = SHOWN_TYPES.find((one) => one in data)
  if (type === undefined)
    return <p className="m-0 px-3 py-2 text-xs text-ink-faint">An output of type {Object.keys(data).join(', ') || 'none'}, not shown.</p>

  const value = textOf(data[type])
  const alt = textOf(data['text/plain']) || 'Output image'
  if (type === 'text/html') return <HtmlOutput html={value} />
  if (type === 'image/svg+xml')
    return <img className="max-w-full bg-white" alt={alt} src={`data:image/svg+xml;charset=utf-8,${encodeURIComponent(value)}`} />
  if (type === 'image/png' || type === 'image/jpeg')
    return <img className="max-w-full" alt={alt} src={`data:${type};base64,${value.replace(/\s/g, '')}`} />
  return <AnsiText text={value} />
}

// Notebook output is untrusted. allow-same-origin without allow-scripts runs nothing inside the frame, and lets the page read its height to fit it.
function HtmlOutput({ html }: { html: string }) {
  const frame = useRef<HTMLIFrameElement>(null)
  const [height, setHeight] = useState(0)
  const fit = () => setHeight(frame.current?.contentDocument?.documentElement.scrollHeight ?? 0)
  return (
    <iframe
      ref={frame}
      title="HTML output"
      sandbox="allow-same-origin"
      srcDoc={`${HTML_FRAME_STYLE}${html}`}
      onLoad={fit}
      style={{ height }}
      className="block w-full border-0 bg-white"
    />
  )
}
