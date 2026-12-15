'use client'

import type { Projects } from '@/types/Project'
import { useJson } from '@/hooks/core/useJson'
import { postJson, putJson } from '@/utils/core/Api'

// Opening or making a project changes what the daemon says, and it tells every page, this one included, to read again.
export function useProjects() {
  const { data, error } = useJson<Projects>('/api/projects', ['resync'])

  return {
    open: data?.open ?? null,
    projects: data?.projects ?? [],
    error,
    openProject: (folder: string) => putJson<Projects>('/api/projects/open', { folder }),
    createProject: (name: string, parent: string) => postJson<Projects>('/api/projects', { name, parent }),
    // The folder the person picks in the platform's dialog, or null when they cancel.
    chooseFolder: async () => (await postJson<{ path: string | null }>('/api/folders/choose', {})).path,
  }
}
