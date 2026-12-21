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
  it('closes each root and folder to begin with', () => {
    expect(keys()).toEqual(['project:', 'repo:site:'])
  })

  it('opens a root and a folder that were toggled, with children one level deeper', () => {
    const rows = flatten(roots, new Set(['project:', 'repo:site:', 'repo:site:src']))
    expect(rows.map((row) => row.key)).toEqual(['project:', 'project:a.md', 'repo:site:', 'repo:site:src', 'repo:site:src/main.rs'])
    expect(rows.map((row) => row.depth)).toEqual([0, 1, 0, 1, 2])
  })

  it('opens a root that was toggled, showing its entries', () => {
    expect(keys(['project:'])).toEqual(['project:', 'project:a.md', 'repo:site:'])
  })

  it('draws a root by its label', () => {
    expect(flatten(roots, new Set())[0]).toMatchObject({ kind: 'group', name: 'handbook', open: false })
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

  it('starts with repository groups and their checkouts collapsed', () => {
    expect(drawn('repo:api')).toEqual(['api', 'site'])
  })

  it('shows checkouts and opens the one on show only when the repository is expanded', () => {
    expect(drawn('repo:api', ['checkouts:repo:api'])).toEqual(['api', '-main', '-feature/login', '-spike', 'site'])
    expect(drawn('repo:api', ['checkouts:repo:api', 'repo:api:'])).toEqual(['api', '-main', '--main.go', '-feature/login', '-spike', 'site'])
    expect(drawn('repo:api:login', ['checkouts:repo:api', 'repo:api:login:'])).toEqual([
      'api',
      '-main',
      '-feature/login',
      '--login.go',
      '-spike',
      'site',
    ])
  })

  it('collapses a repository group and its checkout independently', () => {
    expect(drawn('repo:api', ['checkouts:repo:api'])).toEqual(['api', '-main', '-feature/login', '-spike', 'site'])
  })

  it('gives every row a key of its own', () => {
    const keys = flatten(repository, new Set(['checkouts:repo:api']), 'repo:api').map((row) => row.key)
    expect(new Set(keys).size).toBe(keys.length)
  })
})
