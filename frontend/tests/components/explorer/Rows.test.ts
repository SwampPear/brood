import { describe, expect, it } from 'vitest'
import { flatten, folderKeys } from '@/components/explorer/Rows'
import { refKey } from '@/types/Doc'
import { treeOf } from '@/utils/Tree'

const roots = [{ root: 'repo:handbook' as const, label: 'handbook', entries: treeOf(['notes/deep/a.md', 'top.md']) }]

describe('flatten', () => {
  it('shows only the root row until it is opened', () => {
    expect(flatten(roots, new Set()).map((row) => row.entry.name)).toEqual(['handbook'])
  })

  it('walks into opened folders, one level deeper each', () => {
    const open = new Set([refKey({ root: 'repo:handbook', path: '' }), refKey({ root: 'repo:handbook', path: 'notes' })])
    expect(flatten(roots, open).map((row) => [row.entry.name, row.depth])).toEqual([
      ['handbook', 0],
      ['notes', 1],
      ['deep', 2],
      ['top.md', 1],
    ])
  })
})

describe('folderKeys', () => {
  it('names every folder and the tree itself, and no file', () => {
    expect([...folderKeys(roots)].sort()).toEqual(['repo:handbook:', 'repo:handbook:notes', 'repo:handbook:notes/deep'])
  })
})
