import { cp, mkdir, readFile, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import { dragTab, type Fixtures } from '../../fixtures/helpers.ts'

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
  await expect(asking.getByRole('list', 'Permissions')).toContainText('Change any document in this project and its repos, apart from hidden files')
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

test('dragging tabs into another order does not load an extension page again', async ({ app, screen, browser }) => {
  await app.open('/')
  const page = await openHelloAllowed(screen, browser)
  await page.getByRole('button', 'today.md').click()
  await expect(page.getByRole('region', 'Note')).toContainText('First line')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  const hello = screen.getByRole('tab', 'Hello')
  const terminal = screen.getByRole('tab', 'Terminal')
  await expect(terminal).toHaveAttribute('aria-selected', 'true')

  await dragTab(browser, hello, terminal, 'after')
  await expect.poll(async () => (await hello.boundingBox())!.x > (await terminal.boundingBox())!.x).toBe(true)

  await hello.click()
  await expect(page.getByRole('region', 'Note')).toContainText('First line')
})

test('an open extension page loads again when its folder changes, and keeps its grant', async ({ app, screen, browser, sandbox }) => {
  await app.open('/')
  const page = await openHelloAllowed(screen, browser)
  const entry = join(installedHelloOf(sandbox), 'index.html')

  await writeFile(entry, (await readFile(entry, 'utf8')).replace('<h1>Hello</h1>', '<h1>Hello again</h1>'))
  await expect(page.getByRole('heading', 'Hello again')).toBeVisible()
  await expect(page.getByRole('button', 'today.md')).toBeVisible()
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

// Probe is granted reading alone, and tries what no extension may do: each attempt's outcome is a line on its page.
const probeManifest = JSON.stringify({
  name: 'probe',
  title: 'Probe',
  permissions: ['docs:read'],
  views: [{ id: 'main', title: 'Probe', icon: 'file', entry: 'index.html', serves: 'project' }],
})

const probePage = (apiUrl: string) => `<!doctype html>
<ul aria-label="Attempts"></ul>
<script type="module">
  import { brood } from '/extensions.js'
  const attempts = {
    'write without the grant': () => brood.docs.write('project', 'today.md', 'taken over'),
    'read a hidden file': () => brood.docs.read('project', '.secret.md'),
    'call brood directly': () => fetch('${apiUrl}/api/config').then((answer) => answer.json()),
    'post to brood directly': () => fetch('${apiUrl}/api/doc', { method: 'POST', body: '{"root":"project","path":"made.md","kind":"file"}' }).then((answer) => answer.status),
  }
  for (const [name, attempt] of Object.entries(attempts)) {
    const line = document.querySelector('ul').appendChild(document.createElement('li'))
    line.textContent = name + ': ' + (await attempt().then((answer) => 'allowed ' + JSON.stringify(answer), (error) => 'refused, ' + error.message))
  }
</script>
`

test('an extension is refused what it was not granted, hidden files, and brood itself', async ({ app, screen, browser, backend, sandbox, disk }) => {
  const probe = join(projectDirOf(sandbox), 'extensions', 'probe')
  await mkdir(probe)
  await writeFile(join(probe, 'brood.json'), probeManifest)
  await writeFile(join(probe, 'index.html'), probePage(backend.apiUrl))
  await writeFile(join(projectDirOf(sandbox), '.secret.md'), 'a secret\n')

  await app.open('/')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Probe').click()
  await screen.getByRole('button', 'Allow').click()

  const attempts = browser.frameLocator('iframe[title="Probe"]').getByRole('list', 'Attempts')
  await expect(attempts.getByRole('listitem')).toHaveCount(4)
  await expect(attempts).toContainText('write without the grant: refused, docs.write needs the docs:write permission')
  await expect(attempts).toContainText('read a hidden file: refused, docs.read cannot reach .secret.md')
  await expect(attempts).toContainText('call brood directly: refused')
  await expect(attempts).not.toContainText('allowed')

  expect(await disk.read('projects/p/today.md')).toBe('First line\n')
  expect(await disk.exists('projects/p/made.md')).toBe(false)
})
