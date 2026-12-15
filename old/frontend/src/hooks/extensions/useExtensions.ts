'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Extension } from '@/types/Extension'
import { messageOf } from '@/utils/core/Errors'

// The extensions the open project can show, read again whenever a file under the project's notes changes.
export function useExtensions(project: string | null) {
  const workspace = useWorkspace()
  const [extensions, setExtensions] = useState<Extension[]>([])
  const [loaded, setLoaded] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  // Reads are numbered, and one that answers after a later one began is dropped.
  const reads = useRef(0)

  useEffect(() => {
    const read = ++reads.current
    broodApi.extensions().then(
      (next) => {
        if (read !== reads.current) return
        setExtensions(next)
        setLoaded(true)
        setFailure(null)
      },
      (error) => setFailure(messageOf(error)),
    )
  }, [project, workspace.extensionsHeard])

  return { extensions, loaded, failure }
}
