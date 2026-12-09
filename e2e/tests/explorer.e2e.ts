import { mkdir, rm, writeFile } from 'node:fs/promises'
import { dirname, join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Screen = Parameters<Parameters<typeof test>[1]>[0]['screen']

const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name)

async function treeNames(screen: Screen) {
  const rows = await screen.getByRole('treeitem').all()
  return Promise.all(rows.map((one) => one.getAttribute('aria-label')))
}

async function writeIntoRepo(homeDir: string, files: Record<string, string>) {
  for (const [path, content] of Object.entries(files)) {
    const full = join(homeDir, 'p', '.repos', 'r', path)
    if (path.endsWith('/')) await mkdir(full, { recursive: true })
    else {
      await mkdir(dirname(full), { recursive: true })
      await writeFile(full, content)
    }
  }
}

async function chooseFromRowMenu(screen: Screen, name: string, item: string) {
  await row(screen, name).secondaryTap()
  await screen.getByRole('menuitem', item).click()
}

async function typeNewName(screen: Screen, current: string, name: string) {
  const field = screen.getByRole('textbox', `Rename ${current}`)
  await field.fill(name)
  await field.press('Enter')
}

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.createRepo('r')
})

test('a repo made through the API shows with its README, and folders open and shut', async ({ app, screen, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'docs/guide.md': '# guide\n' })
  await app.open('/')

  await expect(row(screen, 'r')).toHaveAttribute('aria-expanded', 'false')
  await expect(row(screen, 'README.md')).toBeHidden()

  await row(screen, 'r').click()
  await expect(row(screen, 'README.md')).toBeVisible()
  await expect(row(screen, 'guide.md')).toBeHidden()

  await row(screen, 'docs').click()
  await expect(row(screen, 'docs')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'guide.md')).toBeVisible()

  await row(screen, 'docs').click()
  await expect(row(screen, 'guide.md')).toBeHidden()

  await row(screen, 'r').click()
  await expect(row(screen, 'README.md')).toBeHidden()
})

test('what is on disk before the page loads shows folders first, by name, with dot names hidden', async ({ app, screen, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), {
    'b.md': 'b',
    'a.md': 'a',
    'zeta/': '',
    'alpha/inner.md': 'inner',
    '.hidden': 'secret',
    '.git/config': '[core]\n',
  })
  await app.open('/')
  await row(screen, 'r').click()
  await row(screen, 'alpha').click()

  await expect(row(screen, 'inner.md')).toBeVisible()
  expect(await treeNames(screen)).toEqual(['r', 'alpha', 'inner.md', 'zeta', 'a.md', 'b.md', 'README.md'])
  await expect(row(screen, '.hidden')).toBeHidden()
  await expect(row(screen, '.git')).toBeHidden()
})

test('a note, a file and a folder made from the tree land in the tree and on disk', async ({ app, screen, disk, browser }) => {
  await app.open('/')
  await row(screen, 'r').click()

  await browser.keyboard.press('n')
  await typeNewName(screen, 'Untitled.md', 'plan')
  await expect(row(screen, 'plan.md')).toBeVisible()

  await chooseFromRowMenu(screen, 'r', 'New File Here')
  await typeNewName(screen, 'Untitled', 'Makefile')
  await expect(row(screen, 'Makefile')).toBeVisible()

  await chooseFromRowMenu(screen, 'r', 'New Folder Here')
  await typeNewName(screen, 'Untitled', 'docs')
  await expect(row(screen, 'docs')).toBeVisible()

  expect(await disk.list('home/tester/p/.repos/r')).toEqual(['Makefile', 'README.md', 'docs', 'plan.md'])
  expect(await disk.read('home/tester/p/.repos/r/plan.md')).toBe('')
  expect(await disk.list('home/tester/p/.repos/r/docs')).toEqual([])
})

test('a folder’s menu in the tree offers no New Note Here', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'r').secondaryTap()
  await expect(screen.getByRole('menuitem', 'New File Here')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'New Note Here')).toHaveCount(0)
})

test('rename, move and delete from the tree reach the disk', async ({ app, screen, sandbox, disk }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), {
    'draft.md': 'draft',
    'archive/': '',
    'old/a.md': 'a',
    'old/deep/b.md': 'b',
  })
  await app.open('/')
  await row(screen, 'r').click()

  await chooseFromRowMenu(screen, 'draft.md', 'Rename Note')
  await typeNewName(screen, 'draft.md', 'final')
  await expect(row(screen, 'final.md')).toBeVisible()
  await expect.poll(() => disk.exists('home/tester/p/.repos/r/final.md')).toBe(true)
  expect(await disk.exists('home/tester/p/.repos/r/draft.md')).toBe(false)

  await row(screen, 'final.md').dragTo(row(screen, 'archive'))
  await expect.poll(() => disk.exists('home/tester/p/.repos/r/archive/final.md')).toBe(true)
  expect(await disk.read('home/tester/p/.repos/r/archive/final.md')).toBe('draft')
  expect(await disk.exists('home/tester/p/.repos/r/final.md')).toBe(false)

  await chooseFromRowMenu(screen, 'old', 'Delete Folder')
  await screen.getByRole('dialog').getByRole('button', 'Delete').click()
  await expect(row(screen, 'old')).toBeHidden()
  await expect.poll(() => disk.exists('home/tester/p/.repos/r/old')).toBe(false)
  expect(await disk.list('home/tester/p/.repos/r')).toEqual(['README.md', 'archive'])
})

test('a file written to disk while the page is open shows after a reload', async ({ app, screen, browser, sandbox }) => {
  await app.open('/')
  await row(screen, 'r').click()
  await expect(row(screen, 'README.md')).toBeVisible()

  await writeIntoRepo(sandbox.profileDir('tester'), { 'later.md': 'later' })
  await browser.reload()
  await row(screen, 'r').click()
  await expect(row(screen, 'later.md')).toBeVisible()
})

test('what changes on disk while the page is open shows in the tree without a reload', async ({ app, screen, sandbox }) => {
  await app.open('/')
  await row(screen, 'r').click()
  await expect(row(screen, 'README.md')).toBeVisible()

  await writeIntoRepo(sandbox.profileDir('tester'), { 'made-outside.md': 'from a shell' })
  await expect(row(screen, 'made-outside.md')).toBeVisible()

  await rm(join(sandbox.profileDir('tester'), 'p', '.repos', 'r', 'made-outside.md'))
  await expect(row(screen, 'made-outside.md')).toBeHidden()
})

test('deleting a file asks for no name to be typed', async ({ app, screen, disk, sandbox }) => {
  await writeIntoRepo(sandbox.profileDir('tester'), { 'old.md': 'old\n' })
  await app.open('/')
  await row(screen, 'r').click()

  await chooseFromRowMenu(screen, 'old.md', 'Delete Note')
  await expect(screen.getByRole('dialog').getByRole('textbox')).toHaveCount(0)
  await screen.getByRole('dialog').getByRole('button', 'Delete').click()
  await expect.poll(() => disk.exists('home/tester/p/.repos/r/old.md')).toBe(false)
})
