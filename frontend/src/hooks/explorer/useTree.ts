'use client'

import type { Tree } from '@/types/Tree'
import { useJson } from '@/hooks/core/useJson'

export function useTree() {
  const { data, error, reload } = useJson<Tree>('/api/tree')
  return { project: data?.project ?? null, roots: data?.roots ?? [], error, reload }
}
