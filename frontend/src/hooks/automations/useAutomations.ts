'use client'

import { useJson } from '@/hooks/core/useJson'
import type { AutomationRun, Automations } from '@/types/Automation'
import { deleteJson, postJson } from '@/utils/core/Api'

// A project's automations and their runs. An agent's file can stop an automation that runs it, so they are read again with the agents.
export function useAutomations(project: string) {
  const { data, error } = useJson<Automations>(`/api/automations?project=${encodeURIComponent(project)}`, ['automations', 'agents', 'resync'])
  return {
    automations: data?.automations ?? [],
    runs: data?.runs ?? [],
    error,
    run: (name: string) => postJson<AutomationRun>('/api/automations/run', { project, name }),
    stop: (name: string) => deleteJson<null>(`/api/automations/run?${new URLSearchParams({ project, name })}`),
  }
}
