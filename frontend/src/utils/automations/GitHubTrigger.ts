import type { Trigger } from '@/types/Automation'

export const GITHUB_KIND = 'github'

// What a GitHub trigger can start on, as the file's on names it, and the words for it in the menu and before the repo on its node.
export const GITHUB_TRIGGERS = [
  { on: 'pull_request', label: 'New Pull Request', nodeLabel: 'New PR in' },
  { on: 'issue', label: 'New Issue', nodeLabel: 'New issue in' },
]

export const gitHubTriggerOf = (on: string, repo: string): Trigger => ({ kind: GITHUB_KIND, config: { repo, on } })

// The repo and the on a trigger's config names, each empty when it names none, since a file written by hand can hold anything.
export function gitHubSettingsOf(config: unknown): { repo: string; on: string } {
  const { repo, on } = (config ?? {}) as { repo?: unknown; on?: unknown }
  return { repo: typeof repo === 'string' ? repo : '', on: typeof on === 'string' ? on : '' }
}
