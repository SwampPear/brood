'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi, refusalOf } from '@/api/BroodApi'
import type { Agent, AgentList } from '@/types/Agent'
import type { Refusal } from '@/types/Refusal'
import { messageOf } from '@/utils/core/Errors'

const NOTHING_LISTED: AgentList = { agents: [], runs: [] }

// A project's agents and their runs, read again whenever something heard may have changed them.
export function useAgents(project: string, heard: number) {
  const [listed, setListed] = useState<AgentList>(NOTHING_LISTED)
  const [loaded, setLoaded] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  // Reads are numbered, and one that answers after a later one began is dropped.
  const reads = useRef(0)

  const load = async () => {
    const read = ++reads.current
    const next = await broodApi.agents()
    if (read !== reads.current) return
    setListed(next)
    setLoaded(true)
  }

  useEffect(() => {
    load().then(
      () => setFailure(null),
      (error) => setFailure(messageOf(error)),
    )
  }, [project, heard])

  return {
    ...listed,
    loaded,
    failure,
    create: (agent: Agent): Promise<Refusal> => refusalOf(broodApi.createAgent(agent).then(load)),
    save: (agent: Agent): Promise<Refusal> => refusalOf(broodApi.saveAgent(agent).then(load)),
    remove: (name: string): Promise<Refusal> => refusalOf(broodApi.deleteAgent(name).then(load)),
    rename: (from: string, to: string): Promise<Refusal> => refusalOf(broodApi.renameAgent(from, to).then(load)),
    run: (name: string): Promise<Refusal> => refusalOf(broodApi.runAgent(name).then(load)),
    stop: (session: string): Promise<Refusal> => refusalOf(broodApi.closeTerminal(session).then(load)),
  }
}
