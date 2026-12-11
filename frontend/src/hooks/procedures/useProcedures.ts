'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi, refusalOf } from '@/api/BroodApi'
import type { Procedure, ProcedureList } from '@/types/Procedure'
import type { Refusal } from '@/types/Refusal'
import { messageOf } from '@/utils/Errors'

const NOTHING_LISTED: ProcedureList = { procedures: [], runs: [] }

// A project's procedures and their runs, read again whenever something heard may have changed them.
export function useProcedures(project: string, heard: number) {
  const [listed, setListed] = useState<ProcedureList>(NOTHING_LISTED)
  const [loaded, setLoaded] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  // Reads are numbered, and one that answers after a later one began is dropped.
  const reads = useRef(0)

  const load = async () => {
    const read = ++reads.current
    const next = await broodApi.procedures()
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
    create: (procedure: Procedure): Promise<Refusal> => refusalOf(broodApi.createProcedure(procedure).then(load)),
    save: (procedure: Procedure): Promise<Refusal> => refusalOf(broodApi.saveProcedure(procedure).then(load)),
    remove: (name: string): Promise<Refusal> => refusalOf(broodApi.deleteProcedure(name).then(load)),
    rename: (from: string, to: string): Promise<Refusal> => refusalOf(broodApi.renameProcedure(from, to).then(load)),
    run: (name: string): Promise<Refusal> => refusalOf(broodApi.runProcedure(name).then(load)),
    stop: (name: string): Promise<Refusal> => refusalOf(broodApi.stopProcedure(name).then(load)),
    // The question answered is sent with the answer, empty for an agent that stopped without asking, so an answer to one no longer waiting is refused.
    answer: (procedure: string, node: string, question: string, answer: string): Promise<Refusal> =>
      refusalOf(broodApi.answerProcedureStep(procedure, node, question, answer).then(load)),
  }
}
