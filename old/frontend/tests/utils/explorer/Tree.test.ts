import { describe, expect, it } from 'vitest'
import type { TreeEntry } from '@/types/Tree'
import { entryAt, fileEntry, folderOf, insertEntry, isNameTaken, treeOf, untitledIn } from '@/utils/explorer/Tree'

const names = (entries: TreeEntry[]) => entries.map((entry) => entry.name)

describe('treeOf', () => {
  it('builds folders on the way to each file, folders first', () => {
    const tree = treeOf(['b.md', 'notes/a.md', 'a.md', 'empty/'])
    expect(names(tree)).toEqual(['empty', 'notes', 'a.md', 'b.md'])
    expect(entryAt(tree, 'notes/a.md')).toEqual({ kind: 'file', path: 'notes/a.md', name: 'a.md' })
    expect(entryAt(tree, 'empty')).toMatchObject({ kind: 'dir', children: [] })
  })
})

describe('insertEntry and isNameTaken', () => {
  it('lands an entry in its folder, sorted, and sees the name as taken there', () => {
    const tree = insertEntry(treeOf(['notes/b.md']), fileEntry('notes/a.md'))
    const notes = entryAt(tree, 'notes')
    expect(notes?.kind === 'dir' && names(notes.children)).toEqual(['a.md', 'b.md'])
    expect(isNameTaken(tree, 'notes/a.md')).toBe(true)
    expect(isNameTaken(tree, 'a.md')).toBe(false)
  })
})

describe('untitledIn and folderOf', () => {
  it('picks the first free untitled name', () => {
    const tree = treeOf(['notes/Untitled.md', 'notes/Untitled 2.md'])
    expect(untitledIn(tree, 'notes')).toBe('notes/Untitled 3.md')
    expect(untitledIn(tree, '', '')).toBe('Untitled')
  })

  it('puts something asked for on a file beside it', () => {
    const tree = treeOf(['notes/a.md'])
    expect(folderOf(tree, 'notes/a.md')).toBe('notes')
    expect(folderOf(tree, 'notes')).toBe('notes')
  })
})
