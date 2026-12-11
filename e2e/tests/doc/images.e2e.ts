import { mkdir, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]

const ONE_PIXEL_PNG = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNkYAAAAAYAAjCB0C8AAAAASUVORK5CYII=', 'base64')

async function writeIntoRepo(projectsDir: string, path: string, content: string | Buffer) {
  const full = join(projectsDir, 'p', '.repos', 'r', path)
  await mkdir(dirname(full), { recursive: true })
  await writeFile(full, content)
}

async function openFromTree(app: Fixtures['app'], screen: Fixtures['screen'], ...path: string[]) {
  await app.open('/')
  for (const name of ['r', ...path]) await screen.getByRole('treeitem', name).click()
}

const loadedWidthOf = (browser: Fixtures['browser'], alt: string) =>
  browser.evaluate((wanted: string) => document.querySelector<HTMLImageElement>(`img[alt="${wanted}"]`)?.naturalWidth ?? 0, alt)

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.createRepo('r')
})

test('an image opened from the tree shows as the image', async ({ app, screen, browser, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, 'images/dot.png', ONE_PIXEL_PNG)
  await openFromTree(app, screen, 'images', 'dot.png')

  await expect(screen.getByRole('tabpanel', 'dot.png').getByRole('img', 'dot.png')).toBeVisible()
  await expect.poll(() => loadedWidthOf(browser, 'dot.png')).toBe(1)
  await expect(screen.getByRole('tabpanel', 'dot.png').getByRole('alert')).toHaveCount(0)
})

test('an image file that is not a picture says it could not be shown', async ({ app, screen, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, 'logo.png', Buffer.from([0x89, 0x50, 0xff, 0xfe]))
  await openFromTree(app, screen, 'logo.png')

  await expect(screen.getByRole('tabpanel', 'logo.png').getByRole('alert')).toHaveText('logo.png could not be shown.')
})
