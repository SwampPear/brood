'use client'

import { useCallback, useEffect, useRef } from 'react'
import { answerOf, requestOf, type ExtensionHost } from '@/utils/extensions/ExtensionMethods'

// Answers the page in a frame. Both sides post with the target origin *, since a sandboxed page's origin is null: a message is trusted for coming from the frame's own window, never for where it says it is from.
export function useExtensionBridge(host: ExtensionHost) {
  const latest = useRef(host)
  latest.current = host
  const frame = useRef<HTMLIFrameElement | null>(null)
  const loads = useRef(0)

  // A page that goes somewhere else keeps the frame's window, so after a second load nothing in it is answered.
  const frameRef = useCallback((element: HTMLIFrameElement) => {
    frame.current = element
    loads.current = 0
    const countLoad = () => void loads.current++
    element.addEventListener('load', countLoad)
    return () => {
      element.removeEventListener('load', countLoad)
      frame.current = null
    }
  }, [])

  const post = useCallback((message: object) => {
    if (loads.current <= 1) frame.current?.contentWindow?.postMessage({ brood: 1, ...message }, '*')
  }, [])

  useEffect(() => {
    const onMessage = async (event: MessageEvent) => {
      const request = requestOf(event.data)
      const isAsker = () => frame.current !== null && event.source === frame.current.contentWindow
      if (!request || !isAsker() || loads.current > 1) return
      const answer = await answerOf(latest.current, request)
      // A model takes a while, and the frame may hold another page by then, whose own request can have the same id.
      if (isAsker()) post(answer)
    }
    window.addEventListener('message', onMessage)
    return () => window.removeEventListener('message', onMessage)
  }, [post])

  return { frameRef, postEvent: useCallback((event: 'file' | 'theme', payload: object) => post({ event, payload }), [post]) }
}
