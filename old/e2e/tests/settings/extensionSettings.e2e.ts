import { cp, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import type { Fixtures } from '../../fixtures/helpers.ts'

const helloExample = fileURLToPath(new URL('../../../extensions/hello', import.meta.url))

const projectDirOf = (sandbox: Fixtures['sandbox']) => join(sandbox.projectsDir, 'p')

const savedSettings = 'userData/extension-settings/project/p/hello.json'

test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile()
  await api.createProject('p')
  await cp(helloExample, join(projectDirOf(sandbox), 'extensions', 'hello'), { recursive: true })
  await writeFile(join(projectDirOf(sandbox), 'today.md'), 'First line\n')
})

async function openHelloSettings(app: Fixtures['app'], screen: Fixtures['screen']) {
  await app.open('/settings?section=extensions')
  const hello = screen.getByRole('tabpanel', 'Extensions').getByRole('listitem').filter({ hasText: 'Hello' })
  await hello.getByRole('button', 'Settings').click()
}

test('an extension that declares settings offers them in settings, the builtin ones included', async ({ app, screen }) => {
  await app.open('/settings?section=extensions')
  const rows = screen.getByRole('tabpanel', 'Extensions').getByRole('listitem')
  await expect(rows).toHaveCount(3)
  await expect(rows.filter({ hasText: 'Hello' }).getByRole('button', 'Settings')).toBeVisible()
  await expect(rows.filter({ hasText: 'Charts' }).getByRole('button', 'Settings')).toBeVisible()
})

test('the settings sidebar keeps extensions in a group of their own, without a row for each one', async ({ app, screen }) => {
  await app.open('/settings')
  await expect(screen.getByRole('tablist', 'Workflow settings').getByRole('tab')).toHaveText(['Agents', 'Worktrees', 'Models'])
  await expect(screen.getByRole('tablist', 'Extensions settings').getByRole('tab')).toHaveText(['Extensions'])
})

test("brood draws an extension's declared settings from its manifest, with their defaults, and no page of the extension's own", async ({ app, screen, browser }) => {
  await openHelloSettings(app, screen)
  const panel = screen.getByRole('tabpanel', 'Extensions')
  await expect(panel.getByRole('textbox', 'Line to add')).toHaveValue('Hello from an extension.')
  await expect(panel).toContainText('What Add a line writes at the end of the note.')
  await expect(browser.locator('iframe')).toHaveCount(0)
})

test("an extension's settings are saved to disk as they change and shown again after a reload", async ({ app, screen, browser, disk }) => {
  await openHelloSettings(app, screen)
  const line = screen.getByRole('tabpanel', 'Extensions').getByRole('textbox', 'Line to add')
  await line.fill('Hi from settings.')
  await line.press('Enter')
  await expect.poll(async () => JSON.parse(await disk.read(savedSettings))).toEqual({ line: 'Hi from settings.' })

  await browser.reload()
  await expect(screen.getByRole('tabpanel', 'Extensions').getByRole('textbox', 'Line to add')).toHaveValue('Hi from settings.')

  await screen.getByRole('button', 'All extensions').click()
  await expect(screen.getByRole('tabpanel', 'Extensions').getByRole('listitem')).toHaveCount(3)
})

test("an extension's own page reads the settings its settings page saved", async ({ app, screen, browser, disk }) => {
  await openHelloSettings(app, screen)
  const line = screen.getByRole('tabpanel', 'Extensions').getByRole('textbox', 'Line to add')
  await line.fill('Hi from settings.')
  await line.press('Enter')
  await expect.poll(async () => JSON.parse(await disk.read(savedSettings))).toEqual({ line: 'Hi from settings.' })

  await app.open('/')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Hello').click()
  await screen.getByRole('button', 'Allow').click()
  const page = browser.frameLocator('iframe[title="Hello"]')
  await page.getByRole('button', 'today.md').click()
  await page.getByRole('button', 'Add a line').click()
  await expect.poll(() => disk.read('projects/p/today.md')).toBe('First line\nHi from settings.\n')
})
