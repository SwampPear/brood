import { expect } from 'e2e'
import { spawnSync } from 'node:child_process'
import { test } from '../fixtures/brood.ts'

const binary = process.env.BROOD_E2E_DAEMON!

test('the daemon refuses a port that is not one', async ({ sandbox }) => {
  for (const port of ['abc', '0', '70000']) {
    const run = spawnSync(binary, [], {
      env: { PATH: process.env.PATH, HOME: process.env.HOME, BROOD_PORT: port, BROOD_USER_DATA_DIR: sandbox.userDataDir },
      encoding: 'utf8',
      timeout: 5_000,
    })
    expect(run.status).toBe(1)
    expect(run.stderr).toContain('is not a port')
  }
})

test('the daemon listens on loopback only and stops on SIGTERM', async ({ daemon }) => {
  expect(new URL(daemon.apiUrl).hostname).toBe('127.0.0.1')
  await daemon.restart()
  expect((await fetch(`${daemon.apiUrl}/api/health`)).ok).toBe(true)
})
