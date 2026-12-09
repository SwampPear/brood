'use client'

import { useEffect, useState } from 'react'
import { broodApi } from '@/api/BroodApi'
import { isUnsettled } from '@/types/A2A'

// How many of the open project's disputes wait on a ruling, read again whenever its tree does, since a dispute is a file among its notes. Read only while watching.
export function useUnsettledDisputes(watching: boolean, tree: unknown): number {
  const [unsettled, setUnsettled] = useState(0)
  useEffect(() => {
    if (!watching) return setUnsettled(0)
    let current = true
    broodApi
      .disputes()
      .then((disputes) => current && setUnsettled(disputes.filter(isUnsettled).length))
      .catch(() => {})
    return () => {
      current = false
    }
  }, [watching, tree])
  return unsettled
}
