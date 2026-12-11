import { describe, expect, it } from 'vitest'
import { idleFor, sizeOf, sleptNotice } from '@/utils/explorer/BranchSleep'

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
