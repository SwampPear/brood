import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { useExtensionBridge } from '@/hooks/extensions/useExtensionBridge'
import type { WorkspaceEvent } from '@/types/Event'
import type { ExtensionPermission } from '@/types/Extension'
import type { ExtensionHost } from '@/utils/extensions/ExtensionMethods'
import { renderHook } from '../renderHook'

vi.mock('react', async (original) => ({ ...(await original<object>()), ...(await import('../renderHook')).fakeHooks }))

const page = { postMessage: vi.fn() }
const frameElement = Object.assign(new EventTarget(), { contentWindow: page }) as unknown as HTMLIFrameElement
let heard: ((event: WorkspaceEvent) => void) | null = null
const closeEvents = vi.fn()

const host: ExtensionHost = {
  project: 'notes',
  theme: 'light',
  colors: { ink: '#2b2419' },
  source: 'user',
  extension: 'word-count',
  view: 'main',
  api: {
    tree: vi.fn(),
    readDoc: vi.fn(),
    writeDoc: vi.fn(),
    events: vi.fn((handlers) => {
      heard = handlers.onMessage
      return { send: vi.fn(), close: closeEvents }
    }),
    imageDataUrl: vi.fn(),
    extensionSettings: vi.fn(),
    decide: vi.fn(),
    generate: vi.fn(),
  },
  openDoc: vi.fn(),
}

const send = (data: unknown, source: unknown = page) => window.dispatchEvent(Object.assign(new Event('message'), { data, source }))
const settled = () => new Promise((resolve) => setTimeout(resolve))
const bridge = (granted: ExtensionPermission[]) => {
  const view = renderHook(() => useExtensionBridge(granted, host))
  view.result.frameRef(frameElement)
  return view
}

describe('useExtensionBridge', () => {
  beforeEach(() => vi.stubGlobal('window', new EventTarget()))
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.clearAllMocks()
    heard = null
  })

  it("answers a message from its own frame, posting back to the frame's window", async () => {
    bridge([])
    send({ brood: 1, id: 1, method: 'context', params: [] })
    await settled()
    expect(page.postMessage).toHaveBeenCalledWith(
      {
        brood: 1,
        id: 1,
        result: { project: 'notes', root: undefined, theme: 'light', colors: { ink: '#2b2419' }, extension: 'word-count', view: 'main' },
      },
      '*',
    )
  })

  it('answers the page first loaded and no page the frame goes to after it', async () => {
    bridge(['docs:read'])
    frameElement.dispatchEvent(new Event('load'))
    send({ brood: 1, id: 1, method: 'docs.list', params: [] })
    await settled()
    expect(host.api.tree).toHaveBeenCalledTimes(1)

    frameElement.dispatchEvent(new Event('load'))
    send({ brood: 1, id: 2, method: 'docs.list', params: [] })
    await settled()
    expect(host.api.tree).toHaveBeenCalledTimes(1)
  })

  it('counts loads again for a frame mounted after the bridge, as when the grant is read late', async () => {
    const view = renderHook(() => useExtensionBridge(['docs:read'], host))
    send({ brood: 1, id: 1, method: 'docs.list', params: [] })
    await settled()
    expect(host.api.tree).not.toHaveBeenCalled()

    view.result.frameRef(frameElement)
    frameElement.dispatchEvent(new Event('load'))
    frameElement.dispatchEvent(new Event('load'))
    send({ brood: 1, id: 2, method: 'docs.list', params: [] })
    await settled()
    expect(host.api.tree).not.toHaveBeenCalled()
  })

  it('answers a frame mounted again, which has loaded only once', async () => {
    const view = renderHook(() => useExtensionBridge(['docs:read'], host))
    const unmountFrame = view.result.frameRef(frameElement)
    frameElement.dispatchEvent(new Event('load'))
    unmountFrame()
    view.result.frameRef(frameElement)
    frameElement.dispatchEvent(new Event('load'))
    send({ brood: 1, id: 1, method: 'docs.list', params: [] })
    await settled()
    expect(host.api.tree).toHaveBeenCalledTimes(1)
  })

  it('ignores a message from another window, and one not marked brood 1', async () => {
    bridge(['docs:read'])
    send({ brood: 1, id: 1, method: 'docs.list', params: [] }, { postMessage: vi.fn() })
    send({ brood: 1, id: 2, method: 'docs.list', params: [] }, null)
    send({ id: 3, method: 'docs.list', params: [] })
    send({ brood: 2, id: 4, method: 'docs.list', params: [] })
    await settled()
    expect(host.api.tree).not.toHaveBeenCalled()
    expect(page.postMessage).not.toHaveBeenCalled()
  })

  it('forwards tree events only after a subscribe', async () => {
    bridge(['events'])
    expect(host.api.events).not.toHaveBeenCalled()
    send({ brood: 1, id: 1, method: 'events.subscribe', params: ['tree'] })
    await settled()
    expect(page.postMessage).toHaveBeenCalledWith({ brood: 1, id: 1, result: undefined }, '*')
    heard?.({ type: 'automations' })
    heard?.({ type: 'tree', root: 'repo:brood' })
    expect(page.postMessage).toHaveBeenLastCalledWith({ brood: 1, event: 'tree', payload: { root: 'repo:brood' } }, '*')
    expect(page.postMessage).toHaveBeenCalledTimes(2)
  })

  it('forwards no events without the grant', async () => {
    bridge(['docs:read'])
    send({ brood: 1, id: 1, method: 'events.subscribe', params: ['tree'] })
    await settled()
    expect(host.api.events).not.toHaveBeenCalled()
    expect(page.postMessage).toHaveBeenCalledWith(
      { brood: 1, id: 1, error: 'events.subscribe needs the events permission, which this extension was not granted.' },
      '*',
    )
  })

  it('stops listening and forwarding when the pane unmounts', async () => {
    const view = bridge(['events', 'docs:read'])
    send({ brood: 1, id: 1, method: 'events.subscribe', params: ['tree'] })
    await settled()
    view.unmount()
    expect(closeEvents).toHaveBeenCalled()
    send({ brood: 1, id: 2, method: 'docs.list', params: [] })
    await settled()
    expect(host.api.tree).not.toHaveBeenCalled()
  })

  it('sends an event to the page first loaded and to no page the frame goes to after it', () => {
    const view = bridge(['file'])
    frameElement.dispatchEvent(new Event('load'))
    view.result.postEvent('file', { text: 'written on disk' })
    expect(page.postMessage).toHaveBeenLastCalledWith({ brood: 1, event: 'file', payload: { text: 'written on disk' } }, '*')

    frameElement.dispatchEvent(new Event('load'))
    view.result.postEvent('file', { text: 'written again' })
    expect(page.postMessage).toHaveBeenCalledTimes(1)
  })
})
