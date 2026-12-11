import { cp, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import type { Fixtures } from '../../fixtures/helpers.ts'

const helloExample = fileURLToPath(new URL('../../../extensions/hello', import.meta.url))

const projectDirOf = (sandbox: Fixtures['sandbox']) => join(sandbox.projectsDir, 'p')

const installedHelloOf = (sandbox: Fixtures['sandbox']) => join(projectDirOf(sandbox), 'extensions', 'hello')

test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile()
  await api.createProject('p')
  await cp(helloExample, installedHelloOf(sandbox), { recursive: true })
  await writeFile(join(projectDirOf(sandbox), 'today.md'), 'First line\n')
})

async function openHello(screen: Fixtures['screen']) {
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Hello').click()
}

const helloPageOf = (browser: Fixtures['browser']) => browser.frameLocator('iframe[title="Hello"]')

async function openHelloAllowed(screen: Fixtures['screen'], browser: Fixtures['browser']) {
  await openHello(screen)
  await screen.getByRole('button', 'Allow').click()
  const page = helloPageOf(browser)
  await expect(page.getByRole('button', 'today.md')).toBeVisible()
  return page
}

test('an extension asks for its permissions before its page is shown', async ({ app, screen, browser }) => {
  await app.open('/')
  await openHello(screen)

  const asking = screen.getByRole('region', 'Allow Hello')
  await expect(asking).toContainText('An extension of the project p. It asks to:')
  await expect(asking.getByRole('list', 'Permissions')).toContainText('Change any document in this project and its repos.')
  await expect(browser.locator('iframe')).toHaveCount(0)

  await screen.getByRole('button', 'Allow').click()
  await expect(helloPageOf(browser).getByRole('button', 'today.md')).toBeVisible()
})

test('an allowed extension reads a note, changes it on disk and opens it in a tab', async ({ app, screen, browser, disk }) => {
  await app.open('/')
  const page = await openHelloAllowed(screen, browser)

  await page.getByRole('button', 'today.md').click()
  await expect(page.getByRole('region', 'Note')).toContainText('First line')

  await page.getByRole('button', 'Add a line').click()
  await expect(page.getByRole('region', 'Note')).toContainText('Hello from an extension.')
  await expect.poll(() => disk.read('projects/p/today.md')).toBe('First line\nHello from an extension.\n')

  await page.getByRole('button', 'Open in a tab').click()
  await expect(screen.getByRole('tab', 'today')).toHaveAttribute('aria-selected', 'true')
})

test('an extension hears of a note written after it opened', async ({ app, screen, browser, sandbox }) => {
  await app.open('/')
  const page = await openHelloAllowed(screen, browser)

  await writeFile(join(projectDirOf(sandbox), 'later.md'), 'Later\n')
  await expect(page.getByRole('button', 'later.md')).toBeVisible()
})

test('a reload keeps the extension tab open and does not ask again', async ({ app, screen, browser }) => {
  await app.open('/')
  await openHelloAllowed(screen, browser)

  await browser.reload()
  await expect(screen.getByRole('tab', 'Hello')).toHaveAttribute('aria-selected', 'true')
  await expect(helloPageOf(browser).getByRole('button', 'today.md')).toBeVisible()
  await expect(screen.getByRole('region', 'Allow Hello')).toHaveCount(0)
})

test('a manifest that will not parse shows its error in the tab and is no longer offered', async ({ app, screen, browser, sandbox }) => {
  await app.open('/')
  await openHelloAllowed(screen, browser)

  await writeFile(join(installedHelloOf(sandbox), 'brood.json'), '{')
  await expect(screen.getByRole('tabpanel', 'Hello').getByRole('alert')).toBeVisible()

  await screen.getByRole('button', 'New tab').click()
  await expect(screen.getByRole('menuitem', 'Terminal')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Hello')).toHaveCount(0)
})

test('an extension whose folder is removed leaves its tab open, saying so', async ({ app, screen, browser, sandbox }) => {
  await app.open('/')
  await openHelloAllowed(screen, browser)

  await rm(installedHelloOf(sandbox), { recursive: true })
  await expect(screen.getByRole('tabpanel', 'Hello')).toContainText('This extension is no longer installed.')
  await expect(screen.getByRole('tab', 'Hello')).toHaveCount(1)
})
