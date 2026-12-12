import { describe, expect, it } from 'vitest'
import type { Branch } from '@/types/Branch'
import { asleepLabelOf, idleFor, sizeOf, sleepLabelOf, sleptNotice } from '@/utils/explorer/BranchSleep'

describe('sizeOf', () => {
  it('names a size in the largest unit under 1024 of it', () => {
    expect(sizeOf(512)).toBe('0.5 KB')
    expect(sizeOf(3 * 1024 * 1024)).toBe('3.0 MB')
    expect(sizeOf(2.1 * 1024 ** 3)).toBe('2.1 GB')
    expect(sizeOf(300 * 1024 ** 2)).toBe('300 MB')
  })
})

describe('sleptNotice', () => {
  it('names the repo, each branch and the disk freed', () => {
    expect(sleptNotice('api', ['old'], 1024 ** 2)).toBe('Put 1 worktree of api to sleep (old), freeing 1.0 MB. Open a branch to wake it.')
    expect(sleptNotice('api', ['a', 'b'], 1024 ** 3)).toBe('Put 2 worktrees of api to sleep (a, b), freeing 1.0 GB. Open a branch to wake it.')
  })
})

describe('idleFor', () => {
  const now = Date.parse('2026-12-09T12:00:00Z')
  it('counts whole days since', () => {
    expect(idleFor('2026-12-09T08:00:00Z', now)).toBe('active today')
    expect(idleFor('2026-12-08T08:00:00Z', now)).toBe('idle 1 day')
    expect(idleFor('2026-11-09T12:00:00Z', now)).toBe('idle 30 days')
  })
})

describe('sleep labels', () => {
  const now = Date.parse('2026-12-09T12:00:00Z')
  const branch = { name: 'old' } as Branch
  it('names a worktree with how long it has been idle, or why it cannot sleep', () => {
    expect(sleepLabelOf({ ...branch, lastActivity: '2026-12-07T12:00:00Z' }, now)).toBe('old · idle 2 days')
    expect(sleepLabelOf({ ...branch, lastActivity: '2026-12-07T12:00:00Z', blocked: 'has changes' }, now)).toBe('old · has changes')
  })

  it('names an asleep branch with the days it has slept, or says its branch is gone', () => {
    expect(asleepLabelOf({ ...branch, sleptAt: '2026-12-06T12:00:00Z' }, now)).toBe('old · asleep 3d')
    expect(asleepLabelOf(branch, now)).toBe('old · asleep')
    expect(asleepLabelOf({ ...branch, gone: true }, now)).toBe('old · branch gone')
  })
})
