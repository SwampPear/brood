'use client'

import { useEffect, useRef } from 'react'
import type { ExtensionPermission } from '@/types/Extension'
import { answerOf, EXTENSION_METHODS, requestOf, type ExtensionHost } from '@/utils/extensions/ExtensionMethods'

// The page and the host post with the target origin *, since a sandboxed page's origin is null: a message is trusted for coming from the frame's own window, never for where it says it is from.
export function useExtensionBridge(granted: readonly ExtensionPermission[], host: ExtensionHost) {
  const latest = useRef({ granted, host })
  latest.current = { granted, host }
  const frame = useRef<HTMLIFrameElement | null>(null)
  const loads = useRef(0)
  // A page that goes somewhere else keeps the frame's window, so the window alone would hand the grant to whatever page came next. The count starts again with each frame mounted, since the frame may mount after the bridge, once its grant is read.
  const frameRef = useRef((element: HTMLIFrameElement) => {
    frame.current = element
    loads.current = 0
    const countLoad = () => loads.current++
    element.addEventListener('load', countLoad)
    return () => {
      element.removeEventListener('load', countLoad)
      frame.current = null
    }
  }).current
  const post = useRef((message: object) => frame.current?.contentWindow?.postMessage({ brood: 1, ...message }, '*')).current

  useEffect(() => {
    let events: { close: () => void } | null = null
    const subscribe = () => {
      events ??= latest.current.host.api.events({
        onMessage: (event) => {
          if (event.type === 'tree' && loads.current <= 1) post({ event: 'tree', payload: { root: event.root } })
        },
        onLive: () => {},
        onClosedForGood: () => {},
      })
    }
    const onMessage = (event: MessageEvent) => {
      const page = frame.current?.contentWindow
      const request = requestOf(event.data)
      if (!page || event.source !== page || !request || loads.current > 1) return
      answerOf(EXTENSION_METHODS, latest.current.granted, { ...latest.current.host, subscribe }, request).then(post)
    }
    window.addEventListener('message', onMessage)
    return () => {
      window.removeEventListener('message', onMessage)
      events?.close()
    }
  }, [])

  return {
    frameRef,
    postEvent: (event: 'file', payload: object) => loads.current <= 1 && post({ event, payload }),
  }
}
