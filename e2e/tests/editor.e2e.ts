import { chmod, mkdir, rm, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]

const row = (screen: Fixtures['screen'], name: string) => screen.getByRole('treeitem', name)

async function writeIntoRepo(homeDir: string, files: Record<string, string>) {
  for (const [path, content] of Object.entries(files)) {
    const full = join(homeDir, 'p', '.repos', 'r', path)
    await mkdir(dirname(full), { recursive: true })
    await writeFile(full, content)
  }
}

async function waitForText(disk: Fixtures['disk'], path: string, expected: string) {
  const deadline = Date.now() + 10_000
  let text = await disk.read(path)
  while (text !== expected) {
    if (Date.now() > deadline) throw new Error(`${path} holds ${JSON.stringify(text)}, not ${JSON.stringify(expected)}`)
    await new Promise((resolve) => setTimeout(resolve, 100))
    text = await disk.read(path)
  }
}

async function openFromTree(app: Fixtures['app'], screen: Fixtures['screen'], ...path: string[]) {
  await app.open('/')
  for (const name of ['r', ...path]) await row(screen, name).click()
}

async function typeAtEnd(screen: Fixtures['screen'], browser: Fixtures['browser'], tab: string, text: string) {
  const panel = screen.getByRole('tabpanel', tab)
  await expect(panel.getByRole('textbox')).toHaveCount(1)
  await panel.click()
  await browser.keyboard.press('ControlOrMeta+End')
  await browser.keyboard.type(text)
}

async function switchProject(screen: Fixtures['screen'], name: string) {
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Select Project').tap()
  await screen.getByRole('menuitemradio', name).tap()
}

const settle = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms))

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.createRepo('r')
})

test('a note opened from the tree shows its text in a tab, and what is typed reaches disk', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), {
    'notes/plan.md': 'first line\n',
  })
  await openFromTree(app, screen, 'notes', 'plan.md')

  await expect(screen.getByRole('tab', 'plan')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tabpanel', 'plan').getByText('first line')).toBeVisible()

  await typeAtEnd(screen, browser, 'plan', 'second line')
  await waitForText(disk, 'home/tester/p/.repos/r/notes/plan.md', 'first line\nsecond line')
})

test('opening a note that is already open shows its tab rather than a second one', async ({ app, screen }) => {
  await openFromTree(app, screen, 'README.md')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()

  await row(screen, 'README.md').click()
  await expect(screen.getByRole('tab', 'README')).toHaveCount(1)
  await expect(screen.getByRole('tab', 'README')).toHaveAttribute('aria-selected', 'true')
})

test('a note renamed while open keeps its tab, and later edits land under the new name', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'old.md': 'kept\n' })
  await openFromTree(app, screen, 'old.md')

  await row(screen, 'old.md').secondaryTap()
  await screen.getByRole('menuitem', 'Rename Note').click()
  const field = screen.getByRole('textbox', 'Rename old.md')
  await field.fill('new')
  await field.press('Enter')

  await expect(screen.getByRole('tab', 'new')).toBeVisible()
  await typeAtEnd(screen, browser, 'new', 'added')
  await waitForText(disk, 'home/tester/p/.repos/r/new.md', 'kept\nadded')
  expect(await disk.exists('home/tester/p/.repos/r/old.md')).toBe(false)
})

test('a note deleted while open closes its tab', async ({ app, screen, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'gone.md': 'bye\n' })
  await openFromTree(app, screen, 'gone.md')
  await expect(screen.getByRole('tab', 'gone')).toBeVisible()

  await row(screen, 'gone.md').secondaryTap()
  await screen.getByRole('menuitem', 'Delete Note').click()
  await screen.getByRole('dialog').getByRole('button', 'Delete').click()

  await expect(screen.getByRole('tab', 'gone')).toHaveCount(0)
})

test('a file that is not text says so instead of opening', async ({ app, screen, sandbox }) => {
  await mkdir(join(sandbox.profileDir('tester'), 'p', '.repos', 'r'), {
    recursive: true,
  })
  await writeFile(join(sandbox.profileDir('tester'), 'p', '.repos', 'r', 'logo.png'), Buffer.from([0x89, 0x50, 0xff, 0xfe]))
  await openFromTree(app, screen, 'logo.png')

  await expect(screen.getByRole('tabpanel', 'logo.png').getByRole('alert')).toHaveText('logo.png is not text.')
})

test('a note written on disk while it is open shows the new text', async ({ app, screen, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'live.md': 'before\n' })
  await openFromTree(app, screen, 'live.md')
  await expect(screen.getByRole('tabpanel', 'live').getByText('before')).toBeVisible()

  await writeIntoRepo(sandbox.profileDir('tester'), {
    'live.md': 'after an agent wrote\n',
  })
  await expect(screen.getByRole('tabpanel', 'live').getByText('after an agent wrote')).toBeVisible()
})

test('a note removed on disk while it is open says so', async ({ app, screen, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'brief.md': 'here\n' })
  await openFromTree(app, screen, 'brief.md')
  await expect(screen.getByRole('tabpanel', 'brief').getByText('here')).toBeVisible()

  await rm(join(sandbox.profileDir('tester'), 'p', '.repos', 'r', 'brief.md'))
  await expect(screen.getByRole('tabpanel', 'brief').getByRole('alert')).toHaveText('brief.md is not here.')
})

test('text an agent wrote is never saved back over what it writes next', async ({ app, screen, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'agent.md': 'start\n' })
  await openFromTree(app, screen, 'agent.md')
  await expect(screen.getByRole('tabpanel', 'agent').getByText('start')).toBeVisible()

  await writeIntoRepo(sandbox.profileDir('tester'), {
    'agent.md': '1. one\n1. two\n',
  })
  await expect(screen.getByRole('tabpanel', 'agent').getByText('two')).toBeVisible()
  await writeIntoRepo(sandbox.profileDir('tester'), { 'agent.md': 'final\n' })
  await settle(2000)

  expect(await disk.read('home/tester/p/.repos/r/agent.md')).toBe('final\n')
})

test('a save that fails keeps the typing on screen, says why, and lands once it can', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'locked.md': 'kept\n' })
  const folder = join(sandbox.profileDir('tester'), 'p', '.repos', 'r')
  await chmod(folder, 0o555)
  await openFromTree(app, screen, 'locked.md')

  await typeAtEnd(screen, browser, 'locked', 'typed')
  const panel = screen.getByRole('tabpanel', 'locked')
  await expect(panel.getByRole('alert')).toBeVisible()
  await settle(2000)
  await expect(panel.getByText('typed')).toBeVisible()

  await chmod(folder, 0o755)
  await waitForText(disk, 'home/tester/p/.repos/r/locked.md', 'kept\ntyped')
  await expect(panel.getByRole('alert')).toHaveCount(0)
})

test('typing saved as another project opens lands in the project it was typed in', async ({ app, screen, browser, disk, api }) => {
  await api.createProject('q')
  await api.createRepo('r')
  const typedIn = await disk.read('home/tester/p/.repos/r/README.md')
  const elsewhere = await disk.read('home/tester/q/.repos/r/README.md')
  await app.open('/')
  await switchProject(screen, 'p')
  await row(screen, 'r').click()
  await row(screen, 'README.md').click()

  await typeAtEnd(screen, browser, 'README', 'typed in p')
  await switchProject(screen, 'q')

  await waitForText(disk, 'home/tester/p/.repos/r/README.md', `${typedIn}typed in p`)
  expect(await disk.read('home/tester/q/.repos/r/README.md')).toBe(elsewhere)
})

async function switchProfile(screen: Fixtures['screen'], name: string) {
  await screen.getByRole('button', 'Profiles').tap()
  await screen.getByRole('menuitem', 'Select Profile').tap()
  await screen.getByRole('menuitem', name).tap()
}

test('switching to another profile closes the project and its tabs, and switching back brings them back', async ({ app, screen, api }) => {
  await api.createProfile('work')
  await api.request('POST', '/api/profiles/open', { name: 'tester' })
  await openFromTree(app, screen, 'README.md')
  await expect(screen.getByRole('tab', 'README')).toBeVisible()

  await switchProfile(screen, 'work')
  await expect(screen.getByText('No project')).toBeVisible()
  await expect(screen.getByRole('tab', 'README')).toBeHidden()
  await expect(row(screen, 'r')).toBeHidden()

  await switchProfile(screen, 'tester')
  await expect(screen.getByRole('tab', 'README')).toBeVisible()
  await expect(row(screen, 'r')).toBeVisible()
})

test('a project of the same name in another profile opens without the tabs of the first', async ({ app, screen, api }) => {
  await api.createProfile('home')
  await api.createProject('p')
  await api.request('POST', '/api/profiles/open', { name: 'tester' })
  await openFromTree(app, screen, 'README.md')
  await expect(screen.getByRole('tab', 'README')).toBeVisible()

  await switchProfile(screen, 'home')
  await expect(row(screen, 'r')).toBeHidden()
  await expect(screen.getByRole('tab', 'README')).toBeHidden()
  await expect(screen.getByRole('tabpanel', 'README')).toHaveCount(0)

  await switchProfile(screen, 'tester')
  await expect(screen.getByRole('tab', 'README')).toBeVisible()
})

test('typing just before the page reloads is saved', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'quick.md': '' })
  await openFromTree(app, screen, 'quick.md')

  await typeAtEnd(screen, browser, 'quick', 'last words')
  await app.open('/')
  await waitForText(disk, 'home/tester/p/.repos/r/quick.md', 'last words')
})

test('the tree highlights the document whose tab is shown', async ({ app, screen }) => {
  await openFromTree(app, screen, 'README.md')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(row(screen, 'README.md')).not.toHaveAttribute('aria-selected', 'true')

  await screen.getByRole('tab', 'README').click()
  await expect(row(screen, 'README.md')).toHaveAttribute('aria-selected', 'true')
})

test('typing in one of two open notes goes into that note, and still does once the other closes', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), {
    'first.md': '',
    'second.md': 'untouched\n',
  })
  await openFromTree(app, screen, 'first.md')
  await row(screen, 'second.md').click()
  await expect(screen.getByRole('tabpanel', 'second').getByRole('textbox')).toHaveCount(1)

  await screen.getByRole('tab', 'first').click()
  await typeAtEnd(screen, browser, 'first', 'one')
  await browser.keyboard.press('Enter')
  await browser.keyboard.type('two')
  await waitForText(disk, 'home/tester/p/.repos/r/first.md', 'one\ntwo')
  expect(await disk.read('home/tester/p/.repos/r/second.md')).toBe('untouched\n')

  await screen.getByRole('button', 'Close second').click()
  await typeAtEnd(screen, browser, 'first', '')
  await browser.keyboard.press('Enter')
  await browser.keyboard.type('three')
  await waitForText(disk, 'home/tester/p/.repos/r/first.md', 'one\ntwo\nthree')
})

test('a note opens as plain text with line numbers, its markdown left as written', async ({ app, screen, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), {
    'plain.md': '# Title\n\n**bold**\n',
  })
  await openFromTree(app, screen, 'plain.md')
  const panel = screen.getByRole('tabpanel', 'plain')

  await expect(panel.getByText('# Title')).toBeVisible()
  await expect(panel.getByText('**bold**')).toBeVisible()
  await expect(panel.getByText('3', { exact: true })).toBeVisible()
})

test('typing whose save failed survives closing its tab, and is saved when the note opens again', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'stuck.md': 'kept\n' })
  const folder = join(sandbox.profileDir('tester'), 'p', '.repos', 'r')
  await chmod(folder, 0o555)
  await openFromTree(app, screen, 'stuck.md')

  await typeAtEnd(screen, browser, 'stuck', 'typed')
  await expect(screen.getByRole('tabpanel', 'stuck').getByRole('alert')).toBeVisible()
  await screen.getByRole('button', 'Close stuck').click()
  await settle(500)

  await chmod(folder, 0o755)
  await row(screen, 'stuck.md').click()
  await expect(screen.getByRole('tabpanel', 'stuck').getByText('typed')).toBeVisible()
  await waitForText(disk, 'home/tester/p/.repos/r/stuck.md', 'kept\ntyped')
})

test('typing stashed when the page closed is not put back over a file that has changed since', async ({ app, screen, browser, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'race.md': '' })
  await openFromTree(app, screen, 'race.md')
  await typeAtEnd(screen, browser, 'race', 'typed before closing')
  await app.open('/')
  await waitForText(disk, 'home/tester/p/.repos/r/race.md', 'typed before closing')

  await writeIntoRepo(sandbox.profileDir('tester'), {
    'race.md': 'an agent wrote this later\n',
  })
  await app.open('/')
  await expect(screen.getByRole('tabpanel', 'race').getByText('an agent wrote this later')).toBeVisible()
  await settle(1500)
  expect(await disk.read('home/tester/p/.repos/r/race.md')).toBe('an agent wrote this later\n')
})
