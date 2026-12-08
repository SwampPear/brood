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
    const full = join(homeDir, 'p', '.repos', 'r', 'local', path)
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
  await writeIntoRepo(sandbox.projectsDir, { 'docs/guide.md': '# guide\n' })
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
  await writeIntoRepo(sandbox.projectsDir, {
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

test('a note, a file and a folder made from the tree land in the tree and on disk', async ({ app, screen, disk }) => {
  await app.open('/')
  await row(screen, 'r').click()

  await chooseFromRowMenu(screen, 'r', 'New Note Here')
  await typeNewName(screen, 'Untitled.md', 'plan')
  await expect(row(screen, 'plan.md')).toBeVisible()

  await chooseFromRowMenu(screen, 'r', 'New File Here')
  await typeNewName(screen, 'Untitled', 'Makefile')
  await expect(row(screen, 'Makefile')).toBeVisible()

  await chooseFromRowMenu(screen, 'r', 'New Folder Here')
  await typeNewName(screen, 'Untitled', 'docs')
  await expect(row(screen, 'docs')).toBeVisible()

  expect(await disk.list('projects/p/.repos/r/local')).toEqual(['Makefile', 'README.md', 'docs', 'plan.md'])
  expect(await disk.read('projects/p/.repos/r/local/plan.md')).toBe('')
  expect(await disk.list('projects/p/.repos/r/local/docs')).toEqual([])
})

test('rename, move and delete from the tree reach the disk', async ({ app, screen, sandbox, disk }) => {
  await writeIntoRepo(sandbox.projectsDir, {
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
  await expect.poll(() => disk.exists('projects/p/.repos/r/local/final.md')).toBe(true)
  expect(await disk.exists('projects/p/.repos/r/local/draft.md')).toBe(false)

  await row(screen, 'final.md').dragTo(row(screen, 'archive'))
  await expect.poll(() => disk.exists('projects/p/.repos/r/local/archive/final.md')).toBe(true)
  expect(await disk.read('projects/p/.repos/r/local/archive/final.md')).toBe('draft')
  expect(await disk.exists('projects/p/.repos/r/local/final.md')).toBe(false)

  await chooseFromRowMenu(screen, 'old', 'Delete Folder')
  await screen.getByRole('dialog').getByRole('button', 'Delete').click()
  await expect(row(screen, 'old')).toBeHidden()
  await expect.poll(() => disk.exists('projects/p/.repos/r/local/old')).toBe(false)
  expect(await disk.list('projects/p/.repos/r/local')).toEqual(['README.md', 'archive'])
})

test('a file written to disk while the page is open shows after a reload', async ({ app, screen, browser, sandbox }) => {
  await app.open('/')
  await row(screen, 'r').click()
  await expect(row(screen, 'README.md')).toBeVisible()

  await writeIntoRepo(sandbox.projectsDir, { 'later.md': 'later' })
  await browser.reload()
  await row(screen, 'r').click()
  await expect(row(screen, 'later.md')).toBeVisible()
})

test('what changes on disk while the page is open shows in the tree without a reload', async ({ app, screen, sandbox }) => {
  await app.open('/')
  await row(screen, 'r').click()
  await expect(row(screen, 'README.md')).toBeVisible()

  await writeIntoRepo(sandbox.projectsDir, { 'made-outside.md': 'from a shell' })
  await expect(row(screen, 'made-outside.md')).toBeVisible()

  await rm(join(sandbox.projectsDir, 'p', '.repos', 'r', 'local', 'made-outside.md'))
  await expect(row(screen, 'made-outside.md')).toBeHidden()
})

test('deleting a repo asks for its name to be typed, and a file does not', async ({ app, screen, disk, sandbox }) => {
  await writeIntoRepo(sandbox.projectsDir, { 'old.md': 'old\n' })
  await app.open('/')
  await row(screen, 'r').click()

  await chooseFromRowMenu(screen, 'old.md', 'Delete Note')
  await expect(screen.getByRole('dialog').getByRole('textbox')).toHaveCount(0)
  await screen.getByRole('dialog').getByRole('button', 'Delete').click()
  await expect.poll(() => disk.exists('projects/p/.repos/r/local/old.md')).toBe(false)

  await chooseFromRowMenu(screen, 'r', 'Delete Repo')
  const confirm = screen.getByRole('dialog', 'Delete r?')
  await expect(confirm.getByRole('button', 'Delete Repo')).toBeDisabled()
  await confirm.getByLabel('Type r to confirm').fill('r')
  await confirm.getByRole('button', 'Delete Repo').click()
  await expect(row(screen, 'r')).toBeHidden()
  expect(await disk.exists('projects/p/.repos/r')).toBe(false)
})
