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
let worktreesDir = ''

test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })
  repoDir = join(sandbox.homeDir, 'p', '.repos', 'api')
  worktreesDir = join(sandbox.homeDir, 'p', '.brood', 'worktrees', 'api')
})

async function askForBranch(screen: Screen, name: string, from = 'main') {
  await screen.getByRole('button', `Branch ${from}`).click()
  await screen.getByRole('menuitem', 'New branch…').click()
  const prompt = screen.getByRole('dialog', 'New branch')
  await prompt.getByRole('textbox').fill(name)
  await prompt.getByRole('button', 'Create Branch').click()
  return prompt
}

async function newBranch(screen: Screen, name: string, from = 'main') {
  await expect(await askForBranch(screen, name, from)).toBeHidden()
}

test('a new branch gets a checkout in the project’s .brood/worktrees, and the sidebar opens on it', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')

  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  expect(await disk.exists('home/p/.brood/worktrees/api/feature/.git')).toBe(true)
  expect(await disk.exists('home/p/.repos/api/feature')).toBe(false)
  expect(git(join(worktreesDir, 'feature'), 'branch', '--show-current')).toBe('feature')

  await writeFile(join(worktreesDir, 'feature', 'README.md'), '# api, on feature\n')
  await row(screen, 'api').click()
  await expect(row(screen, 'README.md').getByText('M', { exact: true })).toBeVisible()
  expect(git(join(repoDir, 'local'), 'status', '--porcelain')).toBe('')
})

test('a branch with a slash gets a folder with a dash, and keeps its name', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature/login')

  await expect(screen.getByRole('button', 'Branch feature/login')).toBeVisible()
  expect(await disk.exists('home/p/.brood/worktrees/api/feature-login/.git')).toBe(true)
  expect(git(join(worktreesDir, 'feature-login'), 'branch', '--show-current')).toBe('feature/login')
})

test('a new branch is cut from the branch the repo is open on', async ({ app, screen }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  await writeFile(join(worktreesDir, 'feature', 'plan.md'), '# plan\n')
  git(join(worktreesDir, 'feature'), 'add', 'plan.md')
  git(join(worktreesDir, 'feature'), 'commit', '-m', 'plan')

  await newBranch(screen, 'feature-child', 'feature')
  await expect(screen.getByRole('button', 'Branch feature-child')).toBeVisible()
  expect(git(join(worktreesDir, 'feature-child'), 'rev-parse', 'HEAD')).toBe(git(join(worktreesDir, 'feature'), 'rev-parse', 'HEAD'))
  expect(git(join(repoDir, 'local'), 'log', '--format=%s')).not.toContain('plan')
})

test('a branch that already exists is refused in the dialog and nothing is made', async ({ app, screen, disk }) => {
  await app.open('/')
  const prompt = await askForBranch(screen, 'main')

  await expect(prompt.getByRole('alert')).toContainText('The branch main already exists.')
  expect(await disk.exists('home/p/.brood/worktrees/api/main')).toBe(false)
})

test('a name git does not take for a branch is refused in the dialog and nothing is made', async ({ app, screen, disk }) => {
  await app.open('/')
  const prompt = await askForBranch(screen, 'bad..name')

  await expect(prompt.getByRole('alert')).toContainText('is not a name git takes for a branch')
  expect(await disk.exists('home/p/.brood/worktrees/api/bad..name')).toBe(false)
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'bad..name')).toBe('')
})

test('a new branch whose folder is already taken is refused in the dialog', async ({ app, screen }) => {
  await app.open('/')
  await newBranch(screen, 'feature/login')
  await expect(screen.getByRole('button', 'Branch feature/login')).toBeVisible()
  const prompt = await askForBranch(screen, 'feature-login', 'feature/login')

  await expect(prompt.getByRole('alert')).toContainText('already taken')
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'feature-login')).toBe('')
})

test('closing a new branch makes nothing, and the dialog has no cancel button beside its close', async ({ app, screen, disk }) => {
  await app.open('/')
  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitem', 'New branch…').click()
  const prompt = screen.getByRole('dialog', 'New branch')
  await prompt.getByRole('textbox').fill('feature')
  await expect(prompt.getByRole('button', 'Cancel')).toBeHidden()
  await prompt.getByRole('button', 'Close').click()

  await expect(prompt).toBeHidden()
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  expect(await disk.exists('home/p/.brood/worktrees/api/feature')).toBe(false)
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'feature')).toBe('')
})

test('a worktree added from a terminal shows in the branch menu and opens', async ({ app, screen }) => {
  await app.open('/')
  git(join(repoDir, 'local'), 'worktree', 'add', '-b', 'from-shell', join(repoDir, 'from-shell'))

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'from-shell').click()
  await expect(screen.getByRole('button', 'Branch from-shell')).toBeVisible()
})

test('the branch menu lists checkouts and bare branches in one list, with no headings', async ({ app, screen }) => {
  await app.open('/')
  git(join(repoDir, 'local'), 'branch', 'bare')

  await screen.getByRole('button', 'Branch main').click()
  await expect(screen.getByRole('menuitemradio', 'main')).toBeVisible()
  await expect(screen.getByRole('menuitemradio', 'bare')).toBeVisible()
  await expect(screen.getByText('CHECKOUTS')).toBeHidden()
  await expect(screen.getByText('BRANCHES')).toBeHidden()
})

test('removing the open checkout takes its folder, keeps its branch and falls back to local', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()

  await screen.getByRole('button', 'Branch feature').click()
  await screen.getByRole('menuitem', 'Remove a checkout').click()
  await screen.getByRole('menuitem', 'feature').click()
  await screen.getByRole('dialog', 'Remove the feature checkout?').getByLabel('Type feature to confirm').fill('feature')
  await screen.getByRole('dialog', 'Remove the feature checkout?').getByRole('button', 'Remove Checkout').click()

  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  expect(await disk.exists('home/p/.brood/worktrees/api/feature')).toBe(false)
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

  expect(await waitForFile(disk, 'home/p/.brood/worktrees/api/feature/where.txt')).toMatch(/\/p\/\.brood\/worktrees\/api\/feature\n$/)
})

test('a renamed project keeps every worktree working', async ({ app, screen, api, sandbox }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()

  await api.request('PUT', '/api/projects', { from: 'p', to: 'q' })
  const moved = join(sandbox.homeDir, 'q', '.repos', 'api')
  expect(git(join(moved, 'local'), 'status', '--porcelain')).toBe('')
  expect(git(join(sandbox.homeDir, 'q', '.brood', 'worktrees', 'api', 'feature'), 'branch', '--show-current')).toBe('feature')
  await app.open('/')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
})
