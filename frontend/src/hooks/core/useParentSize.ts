'use client'

import { useEffect, useState, type RefObject } from 'react'

// The content box of the element's parent, kept current as the window or the layout changes; null until it has been measured.
export function useParentSize(element: RefObject<HTMLElement | null>) {
  const [size, setSize] = useState<{ width: number; height: number } | null>(null)

  useEffect(() => {
    const parent = element.current?.parentElement
    if (!parent) return
    const observer = new ResizeObserver(([entry]) => setSize({ width: entry!.contentRect.width, height: entry!.contentRect.height }))
    observer.observe(parent)
    return () => observer.disconnect()
  }, [])

  return size
}
