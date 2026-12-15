import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

test('the daemon reports it is up', async ({ daemon }) => {
  const response = await fetch(`${daemon.apiUrl}/api/health`)
  expect(response.status).toBe(200)
  expect(await response.json()).toEqual({ ok: true })
})

test('a page on the site\'s origin may read the daemon and another origin may not', async ({ daemon }) => {
  const allowed = await fetch(`${daemon.apiUrl}/api/health`, { headers: { origin: `http://127.0.0.1:${process.env.BROOD_E2E_WEB_PORT}` } })
  expect(allowed.headers.get('access-control-allow-origin')).toBe(`http://127.0.0.1:${process.env.BROOD_E2E_WEB_PORT}`)
  const other = await fetch(`${daemon.apiUrl}/api/health`, { headers: { origin: 'http://evil.example' } })
  expect(other.headers.get('access-control-allow-origin')).toBeNull()
})
