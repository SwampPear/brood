import { describe, expect, it } from 'vitest'
import { keysWithin, withoutScopes, withScopeKeysRenamed } from '@/utils/core/Scopes'

const open = { p: 1, pq: 2 }

describe('scopes', () => {
  it('renames one project, and leaves a record without it as it was', () => {
    expect(withScopeKeysRenamed(open, 'p', 'r')).toEqual({ r: 1, pq: 2 })
    expect(withScopeKeysRenamed(open, 'gone', 'r')).toBe(open)
  })

  it('removes the projects named, and names only those it holds', () => {
    expect(withoutScopes(open, ['p', 'gone'])).toEqual({ pq: 2 })
    expect(keysWithin(open, ['p', 'gone'])).toEqual(['p'])
  })
})
