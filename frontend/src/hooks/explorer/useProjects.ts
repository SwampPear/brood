'use client'

import type { Projects } from '@/types/Project'
import { useJson } from '@/hooks/core/useJson'
import { postJson, putJson } from '@/utils/core/Api'

export function useProjects() {
  const { data, error, reload } = useJson<Projects>('/api/projects')

  async function openProject(folder: string) {
    await putJson<Projects>('/api/projects/open', { folder })
    await reload()
  }

  async function createProject(name: string, parent: string) {
    await postJson<Projects>('/api/projects', { name, parent })
    await reload()
  }

  // The folder the person picks in the platform's dialog, or null when they cancel.
  async function chooseFolder() {
    return (await postJson<{ path: string | null }>('/api/folders/choose', {})).path
  }

  return { open: data?.open ?? null, projects: data?.projects ?? [], error, openProject, createProject, chooseFolder, reload }
}
