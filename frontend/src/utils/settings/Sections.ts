import type { SettingsScope } from '@/types/Settings'

export const repoSectionId = (name: string) => `repo:${name}`

const PAGE_OF_SCOPE: Record<SettingsScope, string> = { profile: '/settings', project: '/settings/project' }

export const settingsUrlOf = (scope: SettingsScope, sectionId: string, within: Record<string, string> = {}) =>
  `${PAGE_OF_SCOPE[scope]}?${new URLSearchParams({ section: sectionId, ...within })}`
