import type { Extension, ExtensionPermission } from '@/types/Extension'
import { parseStored } from '@/utils/core/Stored'

export const EXTENSION_GRANTS_KEY = 'brood.extensionGrants'

export type ExtensionGrants = Record<string, ExtensionPermission[]>

const PERMISSIONS: readonly ExtensionPermission[] = ['docs:read', 'docs:write', 'tabs', 'events', 'file', 'decide', 'generate']

const isPermission = (value: unknown): value is ExtensionPermission => PERMISSIONS.includes(value as ExtensionPermission)

export const grantKeyOf = (extension: Extension, project: string) => `${extension.source}:${project}:${extension.name}`

export function parseStoredGrants(stored: string | null): ExtensionGrants {
  const parsed = parseStored(stored)
  if (typeof parsed !== 'object' || parsed === null || Array.isArray(parsed)) return {}
  return Object.fromEntries(
    Object.entries(parsed).flatMap(([key, permissions]) => (Array.isArray(permissions) ? [[key, permissions.filter(isPermission)]] : [])),
  )
}

// An extension brood ships with is brood's own code, so it is never asked about.
export const isGranted = (grants: ExtensionGrants, extension: Extension, project: string) =>
  extension.source === 'builtin' || extension.permissions.every((permission) => grants[grantKeyOf(extension, project)]?.includes(permission))

export const withGrant = (grants: ExtensionGrants, extension: Extension, project: string): ExtensionGrants => ({
  ...grants,
  [grantKeyOf(extension, project)]: [...new Set(extension.permissions)].sort(),
})
