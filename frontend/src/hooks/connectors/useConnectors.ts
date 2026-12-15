'use client'

import { useEffect, useState } from 'react'
import { broodApi, refusalOf } from '@/api/BroodApi'
import type { Connector } from '@/types/Connector'
import type { Refusal } from '@/types/Refusal'
import { messageOf } from '@/utils/core/Errors'

// The connectors brood has, read again whenever something heard may have changed them.
export function useConnectors(heard: number) {
  const [connectors, setConnectors] = useState<Connector[]>([])
  const [failure, setFailure] = useState<string | null>(null)

  const load = () =>
    broodApi.connectors().then(
      (next) => {
        setConnectors(next)
        setFailure(null)
      },
      (error) => setFailure(messageOf(error)),
    )

  useEffect(() => {
    void load()
  }, [heard])

  return {
    connectors,
    failure,
    connect: (id: string, token: string): Promise<Refusal> => refusalOf(broodApi.connect(id, token).then(load)),
    disconnect: (id: string): Promise<Refusal> => refusalOf(broodApi.disconnect(id).then(load)),
  }
}
