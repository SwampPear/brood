import { expect } from 'e2e'
import { request } from 'node:http'
import { test } from '../fixtures/brood.ts'

// By node:http, since fetch will not set a Host.
function statusForHost(apiUrl: string, host: string): Promise<number | undefined> {
  return new Promise((resolve, reject) => {
    const asked = request(`${apiUrl}/api/status`, { headers: { Host: host } }, (response) => {
      response.resume()
      resolve(response.statusCode)
    })
    asked.on('error', reject)
    asked.end()
  })
}

test('brood reports it is up', async ({ daemon }) => {
  const response = await fetch(`${daemon.apiUrl}/api/status`)
  expect(response.status).toBe(200)
  expect(await response.json()).toMatchObject({ version: expect.any(String) })
})

test('a page on the site\'s origin may read the daemon and another origin may not', async ({ daemon }) => {
  const allowed = await fetch(`${daemon.apiUrl}/api/status`, { headers: { origin: `http://127.0.0.1:${process.env.BROOD_E2E_WEB_PORT}` } })
  expect(allowed.headers.get('access-control-allow-origin')).toBe(`http://127.0.0.1:${process.env.BROOD_E2E_WEB_PORT}`)
  const other = await fetch(`${daemon.apiUrl}/api/status`, { headers: { origin: 'http://evil.example' } })
  expect(other.status).toBe(403)
  expect(other.headers.get('access-control-allow-origin')).toBeNull()
})

test('a request for a host that is not this computer is refused', async ({ daemon }) => {
  const { port } = new URL(daemon.apiUrl)
  expect(await statusForHost(daemon.apiUrl, `localhost:${port}`)).toBe(200)
  expect(await statusForHost(daemon.apiUrl, `evil.example:${port}`)).toBe(403)
})
