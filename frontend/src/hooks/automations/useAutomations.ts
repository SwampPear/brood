'use client'

import { useEffect, useRef, useState } from 'react'
import { broodApi, refusalOf } from '@/api/BroodApi'
import type { Automation, AutomationList } from '@/types/Automation'
import type { Refusal } from '@/types/Refusal'
import { messageOf } from '@/utils/core/Errors'

const NOTHING_LISTED: AutomationList = { automations: [], runs: [] }

// A project's automations and their runs, read again whenever something heard may have changed them.
export function useAutomations(project: string, heard: number) {
  const [listed, setListed] = useState<AutomationList>(NOTHING_LISTED)
  const [loaded, setLoaded] = useState(false)
  const [failure, setFailure] = useState<string | null>(null)
  // Reads are numbered, and one that answers after a later one began is dropped.
  const reads = useRef(0)

  const load = async () => {
    const read = ++reads.current
    const next = await broodApi.automations()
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
    create: (automation: Automation): Promise<Refusal> => refusalOf(broodApi.createAutomation(automation).then(load)),
    save: (automation: Automation): Promise<Refusal> => refusalOf(broodApi.saveAutomation(automation).then(load)),
    remove: (name: string): Promise<Refusal> => refusalOf(broodApi.deleteAutomation(name).then(load)),
    rename: (from: string, to: string): Promise<Refusal> => refusalOf(broodApi.renameAutomation(from, to).then(load)),
    run: (name: string): Promise<Refusal> => refusalOf(broodApi.runAutomation(name).then(load)),
    stop: (name: string): Promise<Refusal> => refusalOf(broodApi.stopAutomation(name).then(load)),
    // The question answered is sent with the answer, empty for an agent that stopped without asking, so an answer to one no longer waiting is refused.
    answer: (automation: string, node: string, question: string, answer: string): Promise<Refusal> =>
      refusalOf(broodApi.answerAutomationStep(automation, node, question, answer).then(load)),
  }
}
