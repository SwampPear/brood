import { describe, expect, it } from 'vitest'
import type { TreeEntry } from '@/types/Doc'
import { entryAt, fileEntry, folderOf, insertEntry, isNameTaken, moveEntry, removeEntry, treeOf, untitledIn } from '@/utils/Tree'

const names = (entries: TreeEntry[]) => entries.map((entry) => entry.name)

describe('treeOf', () => {
  it('builds folders on the way to each file, folders first', () => {
    const tree = treeOf(['b.md', 'notes/a.md', 'a.md', 'empty/'])
    expect(names(tree)).toEqual(['empty', 'notes', 'a.md', 'b.md'])
    expect(entryAt(tree, 'notes/a.md')).toEqual({ kind: 'file', path: 'notes/a.md', name: 'a.md' })
    expect(entryAt(tree, 'empty')).toMatchObject({ kind: 'dir', children: [] })
  })
})

describe('insertEntry and removeEntry', () => {
  it('lands an entry in its folder, sorted', () => {
    const tree = insertEntry(treeOf(['notes/b.md']), fileEntry('notes/a.md'))
    const notes = entryAt(tree, 'notes')
    expect(notes?.kind === 'dir' && names(notes.children)).toEqual(['a.md', 'b.md'])
  })

  it('takes a folder away with everything in it', () => {
    const tree = removeEntry(treeOf(['notes/a.md', 'top.md']), 'notes')
    expect(names(tree)).toEqual(['top.md'])
  })
})

describe('moveEntry', () => {
  it('carries a folder and rewrites every path under it', () => {
    const tree = moveEntry(treeOf(['notes/deep/a.md', 'archive/']), 'notes', 'archive/notes')
    expect(entryAt(tree, 'archive/notes/deep/a.md')?.path).toBe('archive/notes/deep/a.md')
    expect(entryAt(tree, 'notes')).toBeNull()
  })

  it('renames in place', () => {
    expect(names(moveEntry(treeOf(['a.md']), 'a.md', 'b.md'))).toEqual(['b.md'])
  })

  it('refuses to land on a name already there', () => {
    const tree = treeOf(['a.md', 'b.md'])
    expect(() => moveEntry(tree, 'a.md', 'b.md')).toThrow()
    expect(isNameTaken(tree, 'b.md')).toBe(true)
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
