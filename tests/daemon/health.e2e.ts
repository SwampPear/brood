import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

test('the daemon reports it is up', async ({ daemon }) => {
  const response = await fetch(`${daemon.apiUrl}/api/health`)
  expect(response.status).toBe(200)
  expect(await response.json()).toEqual({ ok: true })
})
