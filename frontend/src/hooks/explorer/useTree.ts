'use client'

import type { Tree } from '@/types/Tree'
import { useJson } from '@/hooks/core/useJson'

export function useTree() {
  const { data, error } = useJson<Tree>('/api/tree', ['tree', 'resync'])
  return { project: data?.project ?? null, roots: data?.roots ?? [], error }
}
