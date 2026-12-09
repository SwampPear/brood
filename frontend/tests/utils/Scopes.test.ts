import { describe, expect, it } from 'vitest'
import { keysWithin, onlyWithin, projectOfScope, scopeOf, withoutScopes, withScopeKeysRenamed } from '@/utils/Scopes'

const open = { 'you/p': 1, 'you/pq': 2, 'work/p': 3 }

describe('scopes', () => {
  it('names a project as its profile knows it, and reads the project back', () => {
    expect(scopeOf('you', 'p')).toBe('you/p')
    expect(projectOfScope('you/p')).toBe('p')
  })

  it('keeps only the scopes of one profile, and none when no profile is open', () => {
    expect(onlyWithin(open, 'you')).toEqual({ 'you/p': 1, 'you/pq': 2 })
    expect(onlyWithin(open, null)).toEqual({})
    expect(onlyWithin({ p: 1 }, 'you')).toEqual({})
  })

  it('renames one project scope, or every scope of a renamed profile', () => {
    expect(withScopeKeysRenamed(open, 'you/p', 'you/r')).toEqual({ 'you/r': 1, 'you/pq': 2, 'work/p': 3 })
    expect(withScopeKeysRenamed(open, 'you', 'me')).toEqual({ 'me/p': 1, 'me/pq': 2, 'work/p': 3 })
  })

  it('removes one project scope, or every scope of a removed profile', () => {
    expect(withoutScopes(open, ['you/p'])).toEqual({ 'you/pq': 2, 'work/p': 3 })
    expect(withoutScopes(open, ['you'])).toEqual({ 'work/p': 3 })
    expect(keysWithin(open, ['you'])).toEqual(['you/p', 'you/pq'])
  })
})
