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
})
