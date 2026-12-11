import { describe, expect, it, vi } from 'vitest'
import type { ExtensionPermission } from '@/types/Extension'
import { answerOf, EXTENSION_METHODS, requestOf, type BridgedHost } from '@/utils/extensions/ExtensionMethods'

const EVERY_PERMISSION: ExtensionPermission[] = ['docs:read', 'docs:write', 'tabs', 'events']

const hostOf = (): BridgedHost => ({
  project: 'notes',
  root: 'repo:brood',
  theme: 'dark',
  extension: 'word-count',
  view: 'main',
  api: {
    tree: vi.fn(async () => [{ root: 'project' as const, entries: [] }]),
    readDoc: vi.fn(async () => 'hello'),
    writeDoc: vi.fn(async () => ({ ok: true as const })),
    events: vi.fn(),
  },
  openDoc: vi.fn(),
  subscribe: vi.fn(),
})

const ask = (host: BridgedHost, method: string, params: unknown[], granted = EVERY_PERMISSION) =>
  answerOf(EXTENSION_METHODS, granted, host, { id: 7, method, params })

describe('extension methods', () => {
  it('tells the page where it is, with no permission needed', async () => {
    expect(await ask(hostOf(), 'context', [], [])).toEqual({
      id: 7,
      result: { project: 'notes', root: 'repo:brood', theme: 'dark', extension: 'word-count', view: 'main' },
    })
  })

  it("reads and writes in the host's project, whatever the page sends", async () => {
    const host = hostOf()
    expect(await ask(host, 'docs.list', [])).toEqual({ id: 7, result: [{ root: 'project', entries: [] }] })
    expect(await ask(host, 'docs.read', ['project', 'today.md', 'elsewhere'])).toEqual({ id: 7, result: 'hello' })
    expect(host.api.readDoc).toHaveBeenCalledWith('notes', 'project', 'today.md')
    expect(await ask(host, 'docs.write', ['repo:brood', 'a.md', 'text'])).toEqual({ id: 7, result: undefined })
    expect(host.api.writeDoc).toHaveBeenCalledWith('notes', 'repo:brood', 'a.md', 'text')
  })

  it('opens a document in a tab and subscribes to tree events', async () => {
    const host = hostOf()
    await ask(host, 'tabs.openDoc', ['project', 'today.md'])
    expect(host.openDoc).toHaveBeenCalledWith({ root: 'project', path: 'today.md' })
    await ask(host, 'events.subscribe', ['tree'])
    expect(host.subscribe).toHaveBeenCalledWith('tree')
  })

  it('refuses each method without its permission, naming it, and does none of it', async () => {
    const host = hostOf()
    const refusals = {
      'docs.list': ['docs:read', []],
      'docs.read': ['docs:read', ['project', 'a.md']],
      'docs.write': ['docs:write', ['project', 'a.md', 'text']],
      'tabs.openDoc': ['tabs', ['project', 'a.md']],
      'events.subscribe': ['events', ['tree']],
    } as const
    for (const [method, [permission, params]] of Object.entries(refusals)) {
      const granted = EVERY_PERMISSION.filter((one) => one !== permission)
      expect(await ask(host, method, [...params], granted)).toEqual({
        id: 7,
        error: `${method} needs the ${permission} permission, which this extension was not granted.`,
      })
    }
    expect(host.api.tree).not.toHaveBeenCalled()
    expect(host.api.readDoc).not.toHaveBeenCalled()
    expect(host.api.writeDoc).not.toHaveBeenCalled()
    expect(host.openDoc).not.toHaveBeenCalled()
    expect(host.subscribe).not.toHaveBeenCalled()
  })

  it('answers an unknown method and a wrong parameter with an error', async () => {
    const host = hostOf()
    expect(await ask(host, 'terminals.open', [])).toEqual({ id: 7, error: 'brood has no method terminals.open.' })
    expect(await ask(host, 'toString', [])).toEqual({ id: 7, error: 'brood has no method toString.' })
    expect(await ask(host, 'docs.read', ['/etc', 'passwd'])).toEqual({
      id: 7,
      error: 'docs.read takes a root, "project" or "repo:<name>", as its first parameter, not "/etc".',
    })
    expect(await ask(host, 'docs.write', ['project', 'a.md', 3])).toEqual({ id: 7, error: 'docs.write takes the text as a string, not 3.' })
    expect(await ask(host, 'events.subscribe', ['terminal'])).toEqual({
      id: 7,
      error: 'events.subscribe takes "tree", the one event brood sends, not "terminal".',
    })
    expect(host.api.readDoc).not.toHaveBeenCalled()
    expect(host.api.writeDoc).not.toHaveBeenCalled()
  })

  it('answers with the error of a call that fails', async () => {
    const host = hostOf()
    host.api.readDoc = vi.fn(async () => Promise.reject(new Error('No document at today.md.')))
    expect(await ask(host, 'docs.read', ['project', 'today.md'])).toEqual({ id: 7, error: 'No document at today.md.' })
  })

  it('takes only a well formed request marked brood 1', () => {
    expect(requestOf({ brood: 1, id: 1, method: 'context', params: [] })).toEqual({ id: 1, method: 'context', params: [] })
    expect(requestOf({ id: 1, method: 'context', params: [] })).toBeNull()
    expect(requestOf({ brood: 1, id: '1', method: 'context', params: [] })).toBeNull()
    expect(requestOf({ brood: 1, id: 1, method: 'context' })).toBeNull()
    expect(requestOf('context')).toBeNull()
  })
})
