import { describe, expect, it, vi } from 'vitest'
import type { ExtensionPermission } from '@/types/Extension'
import { answerOf, EXTENSION_METHODS, requestOf, type BridgedHost } from '@/utils/extensions/ExtensionMethods'

const EVERY_PERMISSION: ExtensionPermission[] = ['docs:read', 'docs:write', 'tabs', 'events']

const hostOf = (): BridgedHost => ({
  project: 'notes',
  root: 'repo:brood',
  theme: 'dark',
  colors: { ink: '#2b2419' },
  source: 'user',
  extension: 'word-count',
  view: 'main',
  api: {
    tree: vi.fn(async () => [{ root: 'project' as const, entries: [] }]),
    readDoc: vi.fn(async () => 'hello'),
    writeDoc: vi.fn(async () => ({ ok: true as const })),
    events: vi.fn(),
    imageDataUrl: vi.fn(async () => 'data:image/png;base64,AAAA'),
    extensionSettings: vi.fn(async () => ({ units: 'mm' })),
    decide: vi.fn(async () => ({ answers: { found: { type: 'boolean' as const, probability: 0.97 } } })),
    generate: vi.fn(async () => ({ value: { holes: 4 } })),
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
      result: { project: 'notes', root: 'repo:brood', theme: 'dark', colors: { ink: '#2b2419' }, extension: 'word-count', view: 'main' },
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

  it("reads the extension's own settings, with no permission needed, and offers no way to write them", async () => {
    const host = hostOf()
    expect(await ask(host, 'settings.read', [], [])).toEqual({ id: 7, result: { units: 'mm' } })
    expect(host.api.extensionSettings).toHaveBeenCalledWith('user', 'word-count')
    expect(await ask(host, 'settings.write', [{ units: 'in' }], [])).toHaveProperty('error')
  })

  it('passes a decision to brood with the decide grant, and refuses one without it or not shaped as one', async () => {
    const host = hostOf()
    const decision = { state: 'a drawing', questions: { found: { type: 'boolean', instructions: 'Is there a hole?' } } }
    expect(await ask(host, 'decide', [decision], [])).toEqual({
      id: 7,
      error: 'decide needs the decide permission, which this extension was not granted.',
    })
    expect(host.api.decide).not.toHaveBeenCalled()
    expect(await ask(host, 'decide', ['a drawing'], ['decide'])).toHaveProperty('error')
    expect(await ask(host, 'decide', [decision], ['decide'])).toEqual({
      id: 7,
      result: { answers: { found: { type: 'boolean', probability: 0.97 } } },
    })
    expect(host.api.decide).toHaveBeenCalledWith(decision)
  })

  it('passes a generation to brood with the generate grant, and refuses one without it or not shaped as one', async () => {
    const host = hostOf()
    const generation = { instructions: 'Four holes.', schema: { type: 'object' } }
    expect(await ask(host, 'generate', [generation], ['decide'])).toEqual({
      id: 7,
      error: 'generate needs the generate permission, which this extension was not granted.',
    })
    expect(host.api.generate).not.toHaveBeenCalled()
    expect(await ask(host, 'generate', ['Four holes.'], ['generate'])).toHaveProperty('error')
    expect(await ask(host, 'generate', [generation], ['generate'])).toEqual({ id: 7, result: { value: { holes: 4 } } })
    expect(host.api.generate).toHaveBeenCalledWith(generation)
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

  it('reaches no hidden file or folder, to read or to change', async () => {
    const host = hostOf()
    for (const path of ['.env', '.git/config', 'notes/.secret.md', '../elsewhere.md']) {
      expect(await ask(host, 'docs.read', ['repo:brood', path])).toEqual({
        id: 7,
        error: `docs.read cannot reach ${path}: an extension reaches no file or folder whose name starts with a dot.`,
      })
      expect(await ask(host, 'docs.write', ['project', path, 'text'])).toEqual({
        id: 7,
        error: `docs.write cannot reach ${path}: an extension reaches no file or folder whose name starts with a dot.`,
      })
    }
    expect(host.api.readDoc).not.toHaveBeenCalled()
    expect(host.api.writeDoc).not.toHaveBeenCalled()
  })

  it("changes nothing in the project's agents, automations and extensions, however the folder is spelled, and still reads them", async () => {
    const host = hostOf()
    for (const path of ['agents/nightly.md', 'Automations/release.md', 'extensions/other/index.html']) {
      const folder = path.split('/')[0].toLowerCase()
      expect(await ask(host, 'docs.write', ['project', path, 'text'])).toEqual({
        id: 7,
        error: `docs.write cannot change ${path}: an extension changes nothing in the project's ${folder} folder.`,
      })
    }
    expect(host.api.writeDoc).not.toHaveBeenCalled()

    await ask(host, 'docs.read', ['project', 'agents/nightly.md'])
    expect(host.api.readDoc).toHaveBeenCalledWith('notes', 'project', 'agents/nightly.md')
    await ask(host, 'docs.write', ['repo:brood', 'agents/nightly.md', 'text'])
    expect(host.api.writeDoc).toHaveBeenCalledWith('notes', 'repo:brood', 'agents/nightly.md', 'text')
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

describe('extension methods for a file handler', () => {
  const askFile = (host: BridgedHost, method: string, params: unknown[]) => ask(host, method, params, ['file'])

  const fileHostOf = () => {
    const file = { path: 'docs/analysis.ipynb', read: vi.fn(() => '{}'), write: vi.fn() }
    return { ...hostOf(), file }
  }

  it('hands the page the file its tab is on, and takes back what is typed', async () => {
    const host = fileHostOf()
    expect(await askFile(host, 'file.read', [])).toEqual({ id: 7, result: { root: 'repo:brood', path: 'docs/analysis.ipynb', text: '{}' } })
    expect(await askFile(host, 'file.write', ['{"cells": []}'])).toEqual({ id: 7, result: undefined })
    expect(host.file.write).toHaveBeenCalledWith('{"cells": []}')
  })

  it('loads an image linked beside the file, and leaves a URL of its own as written', async () => {
    const host = fileHostOf()
    expect(await askFile(host, 'file.imageUrl', ['images/plot.png'])).toEqual({ id: 7, result: 'data:image/png;base64,AAAA' })
    expect(host.api.imageDataUrl).toHaveBeenCalledWith('notes', 'repo:brood', 'docs/images/plot.png')
    expect(await askFile(host, 'file.imageUrl', ['https://example.com/a.png'])).toEqual({ id: 7, result: 'https://example.com/a.png' })
    expect(host.api.imageDataUrl).toHaveBeenCalledTimes(1)
  })

  it('loads no image from a hidden folder', async () => {
    const host = fileHostOf()
    const answer = await askFile(host, 'file.imageUrl', ['../.git/logo.png'])
    expect(answer).toEqual({ id: 7, error: expect.stringContaining('file.imageUrl cannot reach .git/logo.png') })
    expect(host.api.imageDataUrl).not.toHaveBeenCalled()
  })

  it('refuses a page opened as a tab of its own, and one without the grant', async () => {
    expect(await askFile(hostOf(), 'file.read', [])).toEqual({
      id: 7,
      error: expect.stringContaining('file.read is for a page brood opened on a file'),
    })
    const host = fileHostOf()
    expect(await ask(host, 'file.read', [], ['docs:read'])).toEqual({
      id: 7,
      error: 'file.read needs the file permission, which this extension was not granted.',
    })
    expect(host.file.read).not.toHaveBeenCalled()
  })
})
