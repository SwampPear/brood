'use client'

import { useRef, useState, type DragEvent } from 'react'
import { useTimeout } from '@/hooks/core/useTimeout'
import { refKey, type DocPath, type DocRef, type DocRoot, type TreeEntry } from '@/types/Doc'
import { dropFolder, landingPath, movable } from '@/utils/Moves'

const SPRING_MS = 600

export interface TreeDrag {
  dragging: DocRef | null
  // A tree's root is the empty path, so null is the only value meaning no target.
  target: DocRef | null
  start(event: DragEvent, ref: DocRef): void
  overRow(event: DragEvent, root: DocRoot, entry: TreeEntry): void
  overRoot(event: DragEvent): void
  leaveList(event: DragEvent): void
  drop(event: DragEvent, to: DocRef): void
  end(): void
}

interface TreeDragOptions {
  expanded: Set<string>
  onExpand: (ref: DocRef) => void
  onMove: (root: DocRoot, from: string, to: string) => void
  isTaken: (root: DocRoot, path: DocPath) => boolean
}

export function useTreeDrag({ expanded, onExpand, onMove, isTaken }: TreeDragOptions): TreeDrag {
  const [dragging, setDragging] = useState<DocRef | null>(null)
  const [target, setTarget] = useState<DocRef | null>(null)
  // A drag can end outside the window, where no event arrives to cancel the spring; the timeout clears itself on unmount.
  const spring = useTimeout()
  const springing = useRef<string | null>(null)

  function cancelSpring() {
    spring.stop()
    springing.current = null
  }

  function armSpring(root: DocRoot, entry: TreeEntry) {
    const ref = { root, path: entry.path }
    const key = refKey(ref)
    const shut = entry.kind === 'dir' && !expanded.has(key) && key !== (dragging && refKey(dragging))
    if (!shut) return cancelSpring()
    if (springing.current === key) return
    springing.current = key
    spring.start(() => {
      springing.current = null
      onExpand(ref)
    }, SPRING_MS)
  }

  function end() {
    cancelSpring()
    setDragging(null)
    setTarget(null)
  }

  const accepts = (from: DocRef, to: DocRef) => movable(from, to) && !isTaken(to.root, landingPath(from, to))

  // The browser allows a drop only where the default was prevented.
  function claim(event: DragEvent, from: DocRef, to: DocRef) {
    if (!accepts(from, to)) return setTarget(null)
    event.preventDefault()
    event.dataTransfer.dropEffect = 'move'
    setTarget(to)
  }

  return {
    dragging,
    target,

    start(event, ref) {
      event.dataTransfer.effectAllowed = 'move'
      event.dataTransfer.setData('text/plain', refKey(ref))
      setDragging(ref)
    },

    overRow(event, root, entry) {
      if (dragging === null) return
      event.stopPropagation()
      armSpring(root, entry)
      claim(event, dragging, { root, path: dropFolder(entry) })
    },

    // The empty pane behind the rows is the project's root, so a file dropped there comes back out to the top.
    overRoot(event) {
      if (dragging !== null) claim(event, dragging, { root: 'project', path: '' })
    },

    // Drag-leave also fires stepping from a row onto one of its own spans.
    leaveList(event) {
      const to = event.relatedTarget
      if (to instanceof Node && event.currentTarget.contains(to)) return
      cancelSpring()
      setTarget(null)
    },

    drop(event, to) {
      event.preventDefault()
      event.stopPropagation()
      const from = dragging
      end()
      if (!from || !accepts(from, to)) return
      onMove(from.root, from.path, landingPath(from, to))
    },

    end,
  }
}
