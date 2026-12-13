'use client'

import { useEffect, useRef, type RefObject } from 'react'
import type { ExtensionPermission } from '@/types/Extension'
import { answerOf, EXTENSION_METHODS, requestOf, type ExtensionHost } from '@/utils/extensions/ExtensionMethods'

// The page and the host post with the target origin *, since a sandboxed page's origin is null: a message is trusted for coming from the frame's own window, never for where it says it is from.
export function useExtensionBridge(frame: RefObject<HTMLIFrameElement | null>, granted: readonly ExtensionPermission[], host: ExtensionHost) {
  const latest = useRef({ granted, host })
  latest.current = { granted, host }
  const postToFirstPage = useRef<(message: object) => void>(() => {})

  useEffect(() => {
    let events: { close: () => void } | null = null
    const post = (message: object) => frame.current?.contentWindow?.postMessage({ brood: 1, ...message }, '*')
    const subscribe = () => {
      events ??= latest.current.host.api.events({
        onMessage: (event) => {
          if (event.type === 'tree') post({ event: 'tree', payload: { root: event.root } })
        },
        onLive: () => {},
        onClosedForGood: () => {},
      })
    }
    // A page that goes somewhere else keeps the frame's window, so the window alone would hand the grant to whatever page came next.
    let loads = 0
    const onLoad = () => loads++
    frame.current?.addEventListener('load', onLoad)
    postToFirstPage.current = (message) => loads <= 1 && post(message)
    const onMessage = (event: MessageEvent) => {
      const page = frame.current?.contentWindow
      const request = requestOf(event.data)
      if (!page || event.source !== page || !request || loads > 1) return
      answerOf(EXTENSION_METHODS, latest.current.granted, { ...latest.current.host, subscribe }, request).then(post)
    }
    window.addEventListener('message', onMessage)
    return () => {
      window.removeEventListener('message', onMessage)
      frame.current?.removeEventListener('load', onLoad)
      events?.close()
    }
  }, [])

  return (event: 'file', payload: object) => postToFirstPage.current({ event, payload })
}
