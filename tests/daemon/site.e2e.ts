import { expect } from 'e2e'
import { spawnSync } from 'node:child_process'
import { test } from '../fixtures/brood.ts'
import { openNewTab, row, run, seedProject, waitForFile } from '../fixtures/helpers.ts'

for (const host of ['127.0.0.1', 'localhost']) {
  test(`the site the daemon serves on ${host} reads files, hears changes and opens a shell`, async ({ app, screen, browser, daemon, sandbox, disk }) => {
    await seedProject({ daemon, sandbox }, 'handbook', { 'notes.md': 'x' })
    await app.open(daemon.apiUrl.replace('127.0.0.1', host))
    await expect(row(screen, 'notes')).toBeVisible()
    await openNewTab(screen, 'Terminal')
    await expect(screen.getByRole('textbox', 'Terminal input')).toBeFocused()
    await run(browser, 'echo served > made.md')
    expect(await waitForFile(disk, 'projects/handbook/made.md')).toBe('served\n')
    await expect(row(screen, 'made')).toBeVisible()
  })
}

test('the daemon refuses a site folder that holds no site', async ({ sandbox }) => {
  const started = spawnSync(process.env.BROOD_E2E_DAEMON!, [], {
    env: { PATH: process.env.PATH, HOME: process.env.HOME, BROOD_USER_DATA_DIR: sandbox.userDataDir, BROOD_SITE_DIR: sandbox.projectsDir },
    encoding: 'utf8',
    timeout: 5_000,
  })
  expect(started.status).toBe(1)
  expect(started.stderr).toContain('holds no built site')
})
