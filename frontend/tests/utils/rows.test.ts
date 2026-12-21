import { describe, expect, it } from 'vitest'
import type { TreeRoot } from '@/types/Tree'
import { flatten } from '@/utils/explorer/Rows'

const roots: TreeRoot[] = [
  { root: 'project', label: 'handbook', branch: null, entries: [{ kind: 'file', path: 'a.md', name: 'a.md' }] },
  {
    root: 'repo:site',
    label: 'site',
    branch: null,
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

describe('a repository', () => {
  const file = (name: string) => [{ kind: 'file' as const, path: name, name }]
  const repository: TreeRoot[] = [
    { root: 'repo:api', label: 'api', branch: 'main', entries: file('main.go') },
    { root: 'repo:api:login', label: 'feature/login', branch: 'feature/login', entries: file('login.go') },
    { root: 'repo:api:spike', label: 'spike', branch: '', entries: [] },
    ...roots.slice(1),
  ]
  const drawn = (checkout: string, toggled: string[] = []) =>
    flatten(repository, new Set(toggled), checkout).map((row) => `${'-'.repeat(row.depth)}${row.name}`)

  it('holds a row for each checkout, by its branch or else its folder, with only the one on show open', () => {
    expect(drawn('repo:api')).toEqual(['api', '-main', '--main.go', '-feature/login', '-spike', 'site', '-src'])
    expect(drawn('repo:api:login')).toEqual(['api', '-main', '-feature/login', '--login.go', '-spike', 'site', '-src'])
  })

  it('closes whole, and its checkout on show closes by itself', () => {
    expect(drawn('repo:api', ['checkouts:repo:api'])).toEqual(['api', 'site', '-src'])
    expect(drawn('repo:api', ['repo:api:'])).toEqual(['api', '-main', '-feature/login', '-spike', 'site', '-src'])
  })

  it('gives every row a key of its own', () => {
    const keys = flatten(repository, new Set(), 'repo:api').map((row) => row.key)
    expect(new Set(keys).size).toBe(keys.length)
  })
})
