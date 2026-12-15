import { describe, expect, it } from 'vitest'
import type { TreeRoot } from '@/types/Tree'
import { flatten } from '@/utils/explorer/Rows'

const roots: TreeRoot[] = [
  { root: 'project', label: 'handbook', entries: [{ kind: 'file', path: 'a.md', name: 'a.md' }] },
  {
    root: 'repo:site',
    label: 'site',
    entries: [{ kind: 'dir', path: 'src', name: 'src', children: [{ kind: 'file', path: 'src/main.rs', name: 'main.rs' }] }],
  },
]

const keys = (toggled: string[] = []) => flatten(roots, new Set(toggled)).map((row) => row.key)

describe('flatten', () => {
  it('opens each root and closes each folder to begin with', () => {
    expect(keys()).toEqual(['project:', 'project:a.md', 'repo:site:', 'repo:site:src'])
  })

  it('opens a folder that was toggled, and its children are one level deeper', () => {
    const rows = flatten(roots, new Set(['repo:site:src']))
    expect(rows.map((row) => row.key)).toEqual(['project:', 'project:a.md', 'repo:site:', 'repo:site:src', 'repo:site:src/main.rs'])
    expect(rows.map((row) => row.depth)).toEqual([0, 1, 0, 1, 2])
  })

  it('closes a root that was toggled, taking its entries with it', () => {
    expect(keys(['project:'])).toEqual(['project:', 'repo:site:', 'repo:site:src'])
  })

  it('draws a root by its label', () => {
    expect(flatten(roots, new Set())[0]).toMatchObject({ kind: 'group', name: 'handbook', open: true })
  })
})
