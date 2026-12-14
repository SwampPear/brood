import { isValidElement, type ReactElement } from 'react'
import { renderToStaticMarkup } from 'react-dom/server'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { ExtensionView } from '@/components/extensions/ExtensionView'
import type { Extension } from '@/types/Extension'
import { renderHook } from '../../hooks/renderHook'

vi.mock('react', async (original) => ({ ...(await original<object>()), ...(await import('../../hooks/renderHook')).fakeHooks }))
vi.mock('@/hooks/workspace/useWorkspace', () => ({
  useWorkspace: () => ({ active: { name: 'notes' }, theme: { scheme: 'light', colors: {} }, extensionReloads: {} }),
}))
vi.mock('@/hooks/tabs/useTabs', () => ({ useTabs: () => ({ openDoc: () => {} }) }))

const extension: Extension = {
  source: 'project',
  name: 'word-count',
  title: 'Word count',
  permissions: ['docs:read', 'events'],
  views: [{ id: 'main', title: 'Counts', icon: 'file', entry: 'index.html', serves: 'project' }],
  baseUrl: '/extensions/project/notes/word-count/',
}

const stored = new Map<string, string>()
const render = (project = 'notes') => renderHook(() => ExtensionView({ extension, view: extension.views[0], project, active: true }))
const markupOf = (node: unknown) => renderToStaticMarkup(node as ReactElement)

describe('ExtensionView', () => {
  beforeEach(() => {
    stored.clear()
    vi.stubGlobal('window', new EventTarget())
    vi.stubGlobal('localStorage', {
      getItem: (key: string) => stored.get(key) ?? null,
      setItem: (key: string, value: string) => stored.set(key, value),
    })
  })
  afterEach(() => vi.unstubAllGlobals())

  it('asks for the grant first, in plain words, with no iframe', () => {
    const markup = markupOf(render().result)
    expect(markup).toContain('Word count')
    expect(markup).toContain('An extension of the project notes.')
    expect(markup).toContain('Read every document in this project and its repos, apart from hidden files, and send what it reads anywhere.')
    expect(markup).toContain('Know when files change.')
    expect(markup).toMatch(/<button[^>]*>.*Allow<\/button>/)
    expect(markup).not.toContain('<iframe')
  })

  it('shows the page in a sandbox once allowed, and keeps the grant', () => {
    const view = render()
    const asking = view.result
    if (!isValidElement<{ onAllow: () => void }>(asking)) throw new Error('The grant was not shown.')
    asking.props.onAllow()
    view.rerender()
    expect(markupOf(view.result)).toMatch(
      /^<iframe sandbox="allow-scripts" title="Counts" src="http:\/\/127\.0\.0\.1:4242\/extensions\/project\/notes\/word-count\/index\.html"[^>]*><\/iframe>$/,
    )
    expect(JSON.parse(stored.get('brood.extensionGrants') ?? 'null')).toEqual({ 'project:notes:word-count': ['docs:read', 'events'] })
  })

  it('goes straight to the page once granted', () => {
    stored.set('brood.extensionGrants', JSON.stringify({ 'project:notes:word-count': ['docs:read', 'events'] }))
    expect(markupOf(render().result)).toContain('<iframe sandbox="allow-scripts"')
  })

  it('asks for nothing when the extension needs nothing', () => {
    const asksNothing = { ...extension, permissions: [] }
    const markup = markupOf(
      renderHook(() => ExtensionView({ extension: asksNothing, view: extension.views[0], project: 'notes', active: true })).result,
    )
    expect(markup).toContain('<iframe sandbox="allow-scripts"')
  })

  it('shows nothing for a project that is not open', () => {
    stored.set('brood.extensionGrants', JSON.stringify({ 'project:work:word-count': ['docs:read', 'events'] }))
    expect(render('work').result).toBeNull()
  })
})
