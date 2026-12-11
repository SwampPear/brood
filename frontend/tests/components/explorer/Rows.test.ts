import { describe, expect, it } from 'vitest'
import { flatten, folderKeys, groupKey, withCheckoutOpened } from '@/components/explorer/Rows'
import type { TreeRoot } from '@/types/Tree'
import { refKey } from '@/utils/doc/Roots'
import { treeOf } from '@/utils/explorer/Tree'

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

describe('changes', () => {
  const changed = [{ ...roots[0], changes: { 'notes/deep/a.md': 'modified' as const, 'gone.md': 'removed' as const }, ignored: ['top.md'] }]
  const open = new Set([refKey({ root: 'repo:handbook', path: '' }), refKey({ root: 'repo:handbook', path: 'notes' })])
  const rows = Object.fromEntries(flatten(changed, open).map((row) => [row.entry.path, row]))

  it('marks the tree its own row as holding the changes', () => {
    expect(rows[''].holdsChanges).toBe(true)
  })

  it('marks each folder holding a change, however deep', () => {
    expect(rows['notes'].holdsChanges).toBe(true)
    expect(rows['notes/deep'].holdsChanges).toBe(true)
    expect(rows['top.md'].holdsChanges).toBe(false)
  })

  it('gives a file its own change and says when git ignores it', () => {
    expect(rows['top.md']).toMatchObject({ change: undefined, ignored: true })
    expect(rows['notes'].change).toBeUndefined()
  })
})

describe('repo groups', () => {
  const checkouts: TreeRoot[] = [
    { root: 'project', entries: treeOf(['note.md']) },
    { root: 'repo:api', label: 'api', branch: 'main', entries: treeOf(['a.md']), changes: { 'a.md': 'modified' } },
    {
      root: 'repo:api:feature' as const,
      label: 'api · feature',
      branch: 'feature',
      entries: treeOf(['b.md']),
      changes: { 'b.md': 'added' },
    },
    { root: 'repo:loose', label: 'loose', entries: treeOf(['c.md']) },
  ]

  it("puts every checkout of a repo under the repo's own row, named for its branch", () => {
    expect(flatten(checkouts, new Set()).map((row) => [row.entry.name, row.depth, row.group])).toEqual([
      ['note.md', 0, false],
      ['api', 0, true],
      ['loose', 0, false],
    ])
    const open = new Set([groupKey('api'), refKey({ root: 'repo:api:feature', path: '' })])
    expect(flatten(checkouts, open).map((row) => [row.entry.name, row.depth])).toEqual([
      ['note.md', 0],
      ['api', 0],
      ['main', 1],
      ['feature', 1],
      ['b.md', 2],
      ['loose', 0],
    ])
  })

  it('names a detached checkout for its folder, and the primary checkout detached', () => {
    const detached: TreeRoot[] = [
      { root: 'repo:api', label: 'api', branch: '', entries: [] },
      { root: 'repo:api:spike', label: 'api · spike', branch: '', entries: [] },
      { root: 'repo:api:trial', label: 'api · trial', branch: '', entries: [] },
    ]
    expect(flatten(detached, new Set([groupKey('api')])).map((row) => row.entry.name)).toEqual(['api', 'detached', 'spike', 'trial'])
  })

  it('keeps a worktree git cannot read the status of under its repo', () => {
    const unread: TreeRoot[] = [
      { root: 'repo:api', label: 'api', branch: 'main', entries: [] },
      { root: 'repo:api:stuck', label: 'api · stuck', entries: [] },
      { root: 'repo:api:feature', label: 'api · feature', branch: 'feature', entries: [] },
    ]
    expect(flatten(unread, new Set([groupKey('api')])).map((row) => [row.entry.name, row.group])).toEqual([
      ['api', true],
      ['main', false],
      ['stuck', false],
      ['feature', false],
    ])
  })

  it("marks the repo's row as holding the changes in its checkouts", () => {
    expect(flatten(checkouts, new Set()).find((row) => row.group)?.holdsChanges).toBe(true)
  })

  it('names the group among the folders, so an opened repo stays open', () => {
    expect(folderKeys(checkouts).has(groupKey('api'))).toBe(true)
    expect(folderKeys(checkouts).has(groupKey('loose'))).toBe(false)
  })

  it('opens the chosen checkout under its repo and folds the repo’s other checkouts, keeping their folders', () => {
    const open = new Set([
      refKey({ root: 'repo:api', path: '' }),
      refKey({ root: 'repo:api', path: 'docs' }),
      refKey({ root: 'repo:loose', path: '' }),
    ])
    expect([...withCheckoutOpened(open, checkouts, 'repo:api:feature')].sort()).toEqual(
      [groupKey('api'), 'repo:api:docs', 'repo:api:feature:', 'repo:loose:'].sort(),
    )
  })

  it('leaves the tree as it is for a root that is no repo’s checkout', () => {
    const open = new Set([refKey({ root: 'repo:api', path: '' })])
    expect(withCheckoutOpened(open, checkouts, 'project')).toBe(open)
    expect(withCheckoutOpened(open, checkouts, 'repo:loose')).toBe(open)
  })
})
