import { execFileSync } from 'node:child_process'
import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]
type Screen = Fixtures['screen']

const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name)

const git = (dir: string, ...args: string[]) =>
  execFileSync('git', ['-c', 'user.name=Shell', '-c', 'user.email=shell@example.com', ...args], {
    cwd: dir,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  }).trim()

async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path))) {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}

let repoDir = ''

test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })
  repoDir = join(sandbox.homeDir, 'p', '.repos', 'api')
})

async function newBranch(screen: Screen, name: string) {
  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitem', 'New branch…').click()
  const prompt = screen.getByRole('dialog', 'New branch')
  await prompt.getByRole('textbox').fill(name)
  await prompt.getByRole('button', 'Create Branch').click()
  await expect(prompt).toBeHidden()
}

test('a new branch gets a checkout beside local, and the sidebar opens on it', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')

  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  expect(await disk.exists('home/p/.repos/api/feature/.git')).toBe(true)

  await writeFile(join(repoDir, 'feature', 'README.md'), '# api, on feature\n')
  await row(screen, 'api').click()
  await expect(row(screen, 'README.md').getByText('M', { exact: true })).toBeVisible()
  expect(git(join(repoDir, 'local'), 'status', '--porcelain')).toBe('')
})

test('a worktree added from a terminal shows in the branch menu and opens', async ({ app, screen }) => {
  await app.open('/')
  git(join(repoDir, 'local'), 'worktree', 'add', '-b', 'from-shell', join(repoDir, 'from-shell'))

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'from-shell').click()
  await expect(screen.getByRole('button', 'Branch from-shell')).toBeVisible()
})

test('removing the open checkout takes its folder, keeps its branch and falls back to local', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()

  await screen.getByRole('button', 'Branch feature').click()
  await screen.getByRole('menuitem', 'Remove a checkout').click()
  await screen.getByRole('menuitem', 'feature').click()
  await screen.getByRole('dialog', 'Remove the feature checkout?').getByRole('button', 'Remove Checkout').click()

  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  expect(await disk.exists('home/p/.repos/api/feature')).toBe(false)
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'feature')).toContain('feature')
})

test('a terminal opened from a repo starts in its open checkout', async ({ app, screen, browser, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()

  await row(screen, 'api').secondaryTap()
  await screen.getByRole('menuitem', 'New terminal here').click()
  await expect(screen.getByRole('tab', 'Terminal · api')).toHaveAttribute('aria-selected', 'true')
  await screen.getByRole('tabpanel', 'Terminal · api').click()
  await browser.keyboard.type('pwd > where.txt')
  await browser.keyboard.press('Enter')

  expect(await waitForFile(disk, 'home/p/.repos/api/feature/where.txt')).toMatch(/\/p\/\.repos\/api\/feature\n$/)
})

test('a renamed project keeps every worktree working', async ({ app, screen, api, sandbox }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()

  await api.request('PUT', '/api/projects', { from: 'p', to: 'q' })
  const moved = join(sandbox.homeDir, 'q', '.repos', 'api')
  expect(git(join(moved, 'local'), 'status', '--porcelain')).toBe('')
  expect(git(join(moved, 'feature'), 'branch', '--show-current')).toBe('feature')
  await app.open('/')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
})
