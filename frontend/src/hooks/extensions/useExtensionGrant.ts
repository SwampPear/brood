'use client'

import { usePersistedState } from '@/hooks/core/usePersistedState'
import type { Extension } from '@/types/Extension'
import { EXTENSION_GRANTS_KEY, isGranted, parseStoredGrants, withGrant, type ExtensionGrants } from '@/utils/extensions/ExtensionGrants'

// Granted is null until the store has been read, so a view already allowed does not flash its question first. A grant is laid over the store as it is now, since another pane may have granted since this one read it.
export function useExtensionGrant(extension: Extension, project: string) {
  const [grants, setGrants] = usePersistedState<ExtensionGrants | null>(EXTENSION_GRANTS_KEY, null, parseStoredGrants)
  return {
    granted: grants === null ? null : isGranted(grants, extension, project),
    grant: () => setGrants(withGrant(parseStoredGrants(localStorage.getItem(EXTENSION_GRANTS_KEY)), extension, project)),
  }
}
