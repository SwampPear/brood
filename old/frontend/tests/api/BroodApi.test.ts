import { afterEach, describe, expect, it, vi } from 'vitest'
import { ApiRefusal, broodApi, refusalOf } from '@/api/BroodApi'

const answering = (status: number, body: string) => vi.stubGlobal('fetch', async () => new Response(body, { status }))

describe('BroodApi', () => {
  afterEach(() => vi.unstubAllGlobals())

  it("gives the server's reason for a refusal", async () => {
    answering(404, '{"error":"nightly is not running."}')
    await expect(broodApi.stopAutomation('nightly')).rejects.toBeInstanceOf(ApiRefusal)
    expect(await refusalOf(broodApi.stopAutomation('nightly'))).toBe('nightly is not running.')
  })

  it('says which request went unanswered when the server does not know the route', async () => {
    answering(404, '404 page not found\n')
    await expect(broodApi.stopAutomation('nightly')).rejects.toThrow(
      'POST /api/automations/stop answered 404 with nothing brood wrote: the backend may be older than this page and need restarting.',
    )
  })

  describe('extensionFileUrl', () => {
    const extension = { baseUrl: '/extensions/user/word-count/' }
    const apiAt = async (url: string | undefined) => {
      vi.stubEnv('NEXT_PUBLIC_API_URL', url)
      vi.resetModules()
      return (await import('@/api/BroodApi')).broodApi
    }
    afterEach(() => vi.unstubAllEnvs())

    it("puts the backend's address before the extension's path", async () => {
      expect((await apiAt('http://127.0.0.1:5151')).extensionFileUrl(extension, 'index.html')).toBe(
        'http://127.0.0.1:5151/extensions/user/word-count/index.html',
      )
      expect((await apiAt(undefined)).extensionFileUrl(extension, 'index.html')).toBe('http://127.0.0.1:4242/extensions/user/word-count/index.html')
    })

    it("uses the page's own origin when the backend serves the page", async () => {
      vi.stubGlobal('window', { location: { origin: 'http://127.0.0.1:4242' } })
      expect((await apiAt('')).extensionFileUrl(extension, 'pages/main.html')).toBe(
        'http://127.0.0.1:4242/extensions/user/word-count/pages/main.html',
      )
    })
  })
})
