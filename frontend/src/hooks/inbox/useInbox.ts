'use client'

import { useJson } from '@/hooks/core/useJson'
import type { Inbox } from '@/types/Inbox'
import { deleteJson, postJson } from '@/utils/core/Api'

// What waits on the person in a project. A question goes with its shell, so a shell ending reads it again.
export function useInbox(project: string) {
  const { data, error } = useJson<Inbox>(`/api/inbox?project=${encodeURIComponent(project)}`, ['inbox', 'agents', 'terminals', 'resync'])
  return {
    inbox: data,
    error,
    answer: (id: string, answer: string) => postJson('/api/inbox/answer', { id, answer }),
    dismiss: (id: string) => deleteJson(`/api/inbox?id=${encodeURIComponent(id)}`),
  }
}
