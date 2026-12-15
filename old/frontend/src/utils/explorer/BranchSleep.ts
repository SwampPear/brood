import type { Branch } from '@/types/Branch'

const UNITS = ['KB', 'MB', 'GB', 'TB']

export function sizeOf(bytes: number): string {
  let size = bytes / 1024
  let unit = 0
  while (size >= 1024 && unit < UNITS.length - 1) {
    size /= 1024
    unit += 1
  }
  return `${size < 10 ? size.toFixed(1) : Math.round(size)} ${UNITS[unit]}`
}

export function sleptNotice(repo: string, branches: string[], freedBytes: number): string {
  const what = branches.length === 1 ? `1 worktree of ${repo}` : `${branches.length} worktrees of ${repo}`
  return `Put ${what} to sleep (${branches.join(', ')}), freeing ${sizeOf(freedBytes)}. Open a branch to wake it.`
}

const DAY_MS = 24 * 60 * 60 * 1000

export function daysSince(when: string, now: number): number {
  return Math.floor((now - Date.parse(when)) / DAY_MS)
}

export function idleFor(when: string, now: number): string {
  const days = daysSince(when, now)
  return days < 1 ? 'active today' : days === 1 ? 'idle 1 day' : `idle ${days} days`
}

export function sleepLabelOf(branch: Branch, now: number): string {
  const idle = branch.lastActivity ? [idleFor(branch.lastActivity, now)] : []
  return [branch.name, ...(branch.blocked ? [branch.blocked] : idle)].join(' · ')
}

export function asleepLabelOf(branch: Branch, now: number): string {
  if (branch.gone) return `${branch.name} · branch gone`
  return branch.sleptAt ? `${branch.name} · asleep ${daysSince(branch.sleptAt, now)}d` : `${branch.name} · asleep`
}
