import { describe, expect, it } from 'vitest'
import type { Branch } from '@/types/Branch'
import { branchLabelOf, isWorktree } from '@/utils/explorer/Branches'

const branch = (overrides: Partial<Branch>): Branch => ({
  name: 'feature',
  folder: '.brood/worktrees/api/feature',
  checkedOut: true,
  primary: false,
  outside: false,
  detached: false,
  locked: false,
  prunable: false,
  remoteOnly: false,
  ...overrides,
})

describe('branchLabelOf', () => {
  it('follows the name with each mark the branch carries', () => {
    expect(branchLabelOf(branch({}))).toBe('feature')
    expect(branchLabelOf(branch({ locked: true, prunable: true }))).toBe('feature · locked · missing')
  })
})

describe('isWorktree', () => {
  it('is a checked out branch other than the primary one, made inside the project', () => {
    expect(isWorktree(branch({}))).toBe(true)
    expect(isWorktree(branch({ primary: true }))).toBe(false)
    expect(isWorktree(branch({ outside: true }))).toBe(false)
    expect(isWorktree(branch({ checkedOut: false }))).toBe(false)
  })
})
