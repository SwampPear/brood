export const repoSectionId = (name: string) => `repo:${name}`

export const settingsUrlOf = (sectionId: string) => `/settings?${new URLSearchParams({ section: sectionId })}`
