'use client'

import type { Projects } from '@/types/Project'
import { useJson } from '@/hooks/core/useJson'
import { putJson } from '@/utils/core/Api'

export function useProjects() {
  const { data, error, reload } = useJson<Projects>('/api/projects')

  async function open(folder: string) {
    await putJson<Projects>('/api/projects/open', { folder })
    await reload()
  }

  return { open: data?.open ?? null, projects: data?.projects ?? [], error, openProject: open, reload }
}
