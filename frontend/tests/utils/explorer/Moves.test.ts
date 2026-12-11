import { describe, expect, it } from 'vitest'
import { dropFolder, movable } from '@/utils/explorer/Moves'

describe('movable', () => {
  it('refuses moves that do nothing or cannot be done', () => {
    expect(movable({ root: 'repo:handbook', path: 'notes/a.md' }, { root: 'repo:handbook', path: 'notes' })).toBe(false)
    expect(movable({ root: 'repo:handbook', path: 'notes' }, { root: 'repo:handbook', path: 'notes/deep' })).toBe(false)
    expect(movable({ root: 'repo:handbook', path: 'a.md' }, { root: 'repo:api', path: '' })).toBe(false)
    expect(movable({ root: 'repo:handbook', path: 'notes/a.md' }, { root: 'repo:handbook', path: '' })).toBe(true)
  })
})

describe('dropFolder', () => {
  it('lets a file hand its drop to the folder it sits in', () => {
    expect(dropFolder({ kind: 'file', path: 'notes/a.md', name: 'a.md' })).toBe('notes')
    expect(dropFolder({ kind: 'dir', path: 'notes', name: 'notes', children: [] })).toBe('notes')
  })
})
