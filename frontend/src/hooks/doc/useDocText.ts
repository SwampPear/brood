'use client'

import { useEffect, useRef, useState } from 'react'
import { DocSync } from '@/utils/doc/DocSync'
import { readDoc, writeDoc } from '@/utils/doc/Docs'

const FOLLOW_EVERY_MS = 1000

const openSyncs = new Map<string, Set<DocSync>>()

const openKeyOf = (root: string, path: string) => `${root}:${path}`

// Writes what was typed in any tab open on a file, so a move or a delete that follows does not leave it to be written to where the file was.
export async function flushOpenDoc(root: string, path: string) {
  await Promise.all([...(openSyncs.get(openKeyOf(root, path)) ?? [])].map((sync) => sync.flush()))
}

// Writes what was typed in any tab open on a file inside a folder, before the folder is deleted.
export async function flushOpenDocsIn(root: string, folder: string) {
  const inside = openKeyOf(root, `${folder}/`)
  const syncs = [...openSyncs].filter(([key]) => key.startsWith(inside)).flatMap(([, open]) => [...open])
  await Promise.all(syncs.map((sync) => sync.flush()))
}

// A file's text, written back a moment after typing stops and re-read while the tab is shown. `text` is null until the first read lands.
export function useDocText(root: string, path: string, shown: boolean) {
  const [text, setText] = useState<string | null>(null)
  const [failure, setFailure] = useState<string | null>(null)
  const sync = useRef<DocSync | null>(null)

  useEffect(() => {
    const made = new DocSync({
      read: () => readDoc(root, path),
      write: (next, keepalive) => writeDoc(root, path, next, keepalive),
      onText: setText,
      onFailure: setFailure,
    })
    sync.current = made
    const key = openKeyOf(root, path)
    openSyncs.set(key, (openSyncs.get(key) ?? new Set()).add(made))
    const onPageHide = () => made.end(true)
    window.addEventListener('pagehide', onPageHide)
    made.follow()
    return () => {
      window.removeEventListener('pagehide', onPageHide)
      made.end()
      openSyncs.get(key)?.delete(made)
      if (openSyncs.get(key)?.size === 0) openSyncs.delete(key)
      sync.current = null
    }
  }, [root, path])

  useEffect(() => {
    if (!shown) return
    const follow = () => document.visibilityState === 'visible' && sync.current?.follow()
    follow()
    const every = setInterval(follow, FOLLOW_EVERY_MS)
    window.addEventListener('focus', follow)
    return () => {
      clearInterval(every)
      window.removeEventListener('focus', follow)
    }
  }, [root, path, shown])

  return {
    text,
    failure,
    change(next: string) {
      setText(next)
      sync.current?.change(next)
    },
    flush: async () => sync.current?.flush(),
  }
}
