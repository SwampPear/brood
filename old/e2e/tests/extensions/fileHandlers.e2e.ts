import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import { type Fixtures, row } from '../../fixtures/helpers.ts'

const projectDirOf = (sandbox: Fixtures['sandbox']) => join(sandbox.projectsDir, 'p')

// Tally shows a .tally file as a text box of its own, and keeps it in step with the file both ways.
const tallyManifest = JSON.stringify({
  name: 'tally',
  title: 'Tally',
  permissions: ['file'],
  files: [{ extensions: ['tally'], entry: 'index.html', icon: 'file-text' }],
})

const tallyPage = `<!doctype html>
<textarea aria-label="Tally"></textarea>
<p role="status"></p>
<script type="module">
  import { brood } from '/extensions.js'
  const box = document.querySelector('textarea')
  const file = await brood.file.read()
  box.value = file.text
  document.querySelector('p').textContent = file.root + ' ' + file.path
  box.addEventListener('input', () => brood.file.write(box.value))
  await brood.file.onChange(({ text }) => (box.value = text))
</script>
`

test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile()
  await api.createProject('p')
  const tally = join(projectDirOf(sandbox), 'extensions', 'tally')
  await mkdir(tally, { recursive: true })
  await writeFile(join(tally, 'brood.json'), tallyManifest)
  await writeFile(join(tally, 'index.html'), tallyPage)
  await writeFile(join(projectDirOf(sandbox), 'count.tally'), 'one\n')
})

async function openNote(app: Fixtures['app'], screen: Fixtures['screen'], name: string) {
  await app.open('/')
  await row(screen, name).click()
}

const tallyPageOf = (browser: Fixtures['browser']) => browser.frameLocator('iframe[title="count.tally"]')

async function openTallyAllowed(app: Fixtures['app'], screen: Fixtures['screen'], browser: Fixtures['browser']) {
  await openNote(app, screen, 'count.tally')
  await screen.getByRole('button', 'Allow').click()
  const page = tallyPageOf(browser)
  await expect(page.getByRole('textbox', 'Tally')).toHaveValue('one\n')
  return page
}

test('a file an extension claims opens as text until the extension is allowed, then as its page', async ({ app, screen, browser }) => {
  await openNote(app, screen, 'count.tally')

  const panel = screen.getByRole('tabpanel', 'count.tally')
  const asking = panel.getByRole('region', 'Allow Tally')
  await expect(asking).toContainText('Tally can show this file in place of the editor. An extension of the project p. It asks to:')
  await expect(asking.getByRole('list', 'Permissions')).toContainText('Show each file of its kind you open in place of the editor')
  await expect(panel.getByRole('textbox')).toHaveCount(1)
  await expect(browser.locator('iframe')).toHaveCount(0)

  await screen.getByRole('button', 'Allow').click()
  const page = tallyPageOf(browser)
  await expect(page.getByRole('textbox', 'Tally')).toHaveValue('one\n')
  await expect(page.getByRole('status')).toHaveText('project count.tally')
  await expect(screen.getByRole('region', 'Allow Tally')).toHaveCount(0)
})

test("typing in an extension's page reaches the file on disk", async ({ app, screen, browser, disk }) => {
  const page = await openTallyAllowed(app, screen, browser)

  await page.getByRole('textbox', 'Tally').fill('one\ntwo\n')
  await expect.poll(() => disk.read('projects/p/count.tally')).toBe('one\ntwo\n')
})

test("a file written on disk while it is open shows in the extension's page", async ({ app, screen, browser, sandbox }) => {
  const page = await openTallyAllowed(app, screen, browser)

  await writeFile(join(projectDirOf(sandbox), 'count.tally'), 'one\ntwo\nthree\n')
  await expect(page.getByRole('textbox', 'Tally')).toHaveValue('one\ntwo\nthree\n')
})

test("a file tab keeps its text when its extension's page loads again", async ({ app, screen, browser, sandbox }) => {
  const page = await openTallyAllowed(app, screen, browser)
  await page.getByRole('textbox', 'Tally').fill('one\ntwo\n')

  const changedPage = tallyPage.replace('<textarea', '<h1>Tally again</h1>\n<textarea')
  await writeFile(join(projectDirOf(sandbox), 'extensions', 'tally', 'index.html'), changedPage)
  await expect(page.getByRole('heading', 'Tally again')).toBeVisible()
  await expect(page.getByRole('textbox', 'Tally')).toHaveValue('one\ntwo\n')
})

// This page listens for changes only when asked, so the test can write the file on disk between the page reading it and listening.
const lateListenerPage = `<!doctype html>
<textarea aria-label="Tally"></textarea>
<p role="status"></p>
<button>Listen</button>
<script type="module">
  import { brood } from '/extensions.js'
  const box = document.querySelector('textarea')
  box.value = (await brood.file.read()).text
  addEventListener('message', (event) => {
    if (event.data?.event === 'file') document.querySelector('p').textContent = 'Changed on disk'
  })
  document.querySelector('button').addEventListener('click', () => brood.file.onChange(({ text }) => (box.value = text)))
</script>
`

test('a file written on disk before the page listens still reaches the page', async ({ app, screen, browser, sandbox }) => {
  await writeFile(join(projectDirOf(sandbox), 'extensions', 'tally', 'index.html'), lateListenerPage)
  const page = await openTallyAllowed(app, screen, browser)

  await writeFile(join(projectDirOf(sandbox), 'count.tally'), 'one\ntwo\n')
  await expect(page.getByRole('status')).toHaveText('Changed on disk')
  await page.getByRole('button', 'Listen').click()
  await expect(page.getByRole('textbox', 'Tally')).toHaveValue('one\ntwo\n')
})

test('a file no extension claims still opens in the editor', async ({ app, screen, browser, sandbox }) => {
  await writeFile(join(projectDirOf(sandbox), 'plain.txt'), 'plain\n')
  await openNote(app, screen, 'plain.txt')

  await expect(screen.getByRole('tabpanel', 'plain.txt').getByRole('textbox')).toHaveCount(1)
  await expect(browser.locator('iframe')).toHaveCount(0)
})
