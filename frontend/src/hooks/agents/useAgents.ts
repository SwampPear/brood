'use client'

import { useJson } from '@/hooks/core/useJson'
import type { AgentRun, Agents } from '@/types/Agent'
import { postJson } from '@/utils/core/Api'
import { endShell } from '@/utils/terminal/Shells'

// A project's agents and their runs.
export function useAgents(project: string) {
  const { data, error } = useJson<Agents>(`/api/agents?project=${encodeURIComponent(project)}`, ['agents', 'resync'])
  return {
    agents: data?.agents ?? [],
    runs: data?.runs ?? [],
    error,
    run: (name: string) => postJson<AgentRun>('/api/agents/run', { project, name }),
    stop: (run: AgentRun) => endShell(run.session),
  }
}
