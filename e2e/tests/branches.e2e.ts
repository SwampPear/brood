import { execFileSync } from 'node:child_process'
import { mkdir, writeFile } from 'node:fs/promises'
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
  repoDir = join(sandbox.projectsDir, 'p', '.repos', 'api')
  worktreesDir = join(sandbox.projectsDir, 'p', '.brood', 'worktrees', 'api')
})

async function askForBranch(screen: Screen, name: string, from = 'main') {
  await screen.getByRole('button', `Branch ${from}`).click()
  await screen.getByRole('menuitem', 'New Branch').click()
  const prompt = screen.getByRole('dialog', 'New Branch')
  await prompt.getByRole('textbox').fill(name)
  await prompt.getByRole('button', 'Create Branch').click()
  return prompt
}

async function newBranch(screen: Screen, name: string, from = 'main') {
  await expect(await askForBranch(screen, name, from)).toBeHidden()
}

async function terminalFrom(screen: Screen, rowName: string) {
  await row(screen, rowName).secondaryTap()
  await screen.getByRole('menuitem', 'New Terminal Here').click()
  await expect(screen.getByRole('tab', `Terminal · ${rowName}`)).toHaveAttribute('aria-selected', 'true')
}

async function closeWorktree(screen: Screen, rowName: string) {
  await screen.getByRole('button', `Options for ${rowName}`).click()
  await screen.getByRole('menuitem', 'Close Worktree').click()
}

test('a new branch gets a worktree in the project’s .brood/worktrees, shown beside the repo in the sidebar', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')

  await expect(row(screen, 'api · feature')).toBeVisible()
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature/.git')).toBe(true)
  expect(await disk.exists('projects/p/.repos/api/feature')).toBe(false)
  expect(git(join(worktreesDir, 'feature'), 'branch', '--show-current')).toBe('feature')

  await writeFile(join(worktreesDir, 'feature', 'README.md'), '# api, on feature\n')
  await row(screen, 'api · feature').click()
  await expect(row(screen, 'README.md').getByText('M', { exact: true })).toBeVisible()
  expect(git(join(repoDir, 'local'), 'status', '--porcelain')).toBe('')
})

test('a branch with a slash gets a folder with a dash, and keeps its name', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature/login')

  await expect(row(screen, 'api · feature/login')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature-login/.git')).toBe(true)
  expect(git(join(worktreesDir, 'feature-login'), 'branch', '--show-current')).toBe('feature/login')
})

test('the branch menu follows the tab on show, and a branch is cut from its worktree', async ({ app, screen }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()
  await writeFile(join(worktreesDir, 'feature', 'plan.md'), '# plan\n')
  git(join(worktreesDir, 'feature'), 'add', 'plan.md')
  git(join(worktreesDir, 'feature'), 'commit', '-m', 'plan')

  await terminalFrom(screen, 'api · feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  await newBranch(screen, 'feature-child', 'feature')
  await expect(row(screen, 'api · feature-child')).toBeVisible()
  expect(git(join(worktreesDir, 'feature-child'), 'rev-parse', 'HEAD')).toBe(git(join(worktreesDir, 'feature'), 'rev-parse', 'HEAD'))
  expect(git(join(repoDir, 'local'), 'log', '--format=%s')).not.toContain('plan')
})

test('a branch that already exists is refused in the dialog and nothing is made', async ({ app, screen, disk }) => {
  await app.open('/')
  const prompt = await askForBranch(screen, 'main')

  await expect(prompt.getByRole('alert')).toContainText('The branch main already exists.')
  expect(await disk.exists('projects/p/.brood/worktrees/api/main')).toBe(false)
})

test('a name git does not take for a branch is refused in the dialog and nothing is made', async ({ app, screen, disk }) => {
  await app.open('/')
  const prompt = await askForBranch(screen, 'bad..name')

  await expect(prompt.getByRole('alert')).toContainText('is not a name git takes for a branch')
  expect(await disk.exists('projects/p/.brood/worktrees/api/bad..name')).toBe(false)
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'bad..name')).toBe('')
})

test('a new branch whose folder is already taken is refused in the dialog', async ({ app, screen }) => {
  await app.open('/')
  await newBranch(screen, 'feature/login')
  await expect(row(screen, 'api · feature/login')).toBeVisible()
  const prompt = await askForBranch(screen, 'feature-login')

  await expect(prompt.getByRole('alert')).toContainText('already taken')
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'feature-login')).toBe('')
})

test('closing a new branch makes nothing, and the dialog has no cancel button beside its close', async ({ app, screen, disk }) => {
  await app.open('/')
  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitem', 'New Branch').click()
  const prompt = screen.getByRole('dialog', 'New Branch')
  await prompt.getByRole('textbox').fill('feature')
  await expect(prompt.getByRole('button', 'Cancel')).toBeHidden()
  await prompt.getByRole('button', 'Close').click()

  await expect(prompt).toBeHidden()
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature')).toBe(false)
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'feature')).toBe('')
})

test('a branch opened from the menu shows beside the repo, each with its own files', async ({ app, screen }) => {
  await app.open('/')
  git(join(repoDir, 'local'), 'worktree', 'add', '-b', 'from-shell', join(repoDir, 'from-shell'))
  await writeFile(join(repoDir, 'from-shell', 'only-here.md'), '# only on from-shell\n')

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'from-shell').click()
  await expect(row(screen, 'api · from-shell')).toBeVisible()
  await row(screen, 'api · from-shell').click()
  await expect(row(screen, 'only-here.md')).toBeVisible()
  await expect(screen.getByRole('treeitem', 'README.md')).toHaveCount(1)

  await row(screen, 'api').first().click()
  await expect(screen.getByRole('treeitem', 'README.md')).toHaveCount(2)
  await expect(screen.getByRole('treeitem', 'only-here.md')).toHaveCount(1)

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'from-shell').click()
  await expect(screen.getByRole('treeitem', 'api · from-shell')).toHaveCount(1)
})

test('the default branch’s worktree sits on top of its repo in the sidebar, by the repo’s name alone, and every other checkout carries its branch', async ({
  app,
  screen,
}) => {
  git(join(repoDir, 'local'), 'switch', '-c', 'work')
  await app.open('/')
  await newBranch(screen, 'feature', 'work')
  await expect(row(screen, 'api · feature')).toBeVisible()

  await screen.getByRole('button', 'Branch work').click()
  await screen.getByRole('menuitemradio', 'main').click()
  await expect(screen.getByRole('treeitem', 'api', { exact: true })).toHaveCount(1)
  await expect(row(screen, 'api · work')).toBeVisible()

  const names = await Promise.all((await screen.getByRole('treeitem').all()).map((one) => one.getAttribute('aria-label')))
  expect(names.filter((name) => name?.startsWith('api'))).toEqual(['api', 'api · work', 'api · feature'])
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

test('the branch menu offers no way to remove a checkout', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()

  await screen.getByRole('button', 'Branch main').click()
  await expect(screen.getByRole('menuitem', 'New Branch')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Remove a checkout')).toBeHidden()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature/.git')).toBe(true)
})

test('closing a worktree from its three-dot menu takes its checkout and its row at once, with no confirmation, and keeps its branch', async ({
  app,
  screen,
  disk,
}) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()

  await closeWorktree(screen, 'api · feature')

  await expect(screen.getByRole('dialog')).toBeHidden()
  await expect(row(screen, 'api · feature')).toBeHidden()
  await expect(row(screen, 'api')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature')).toBe(false)
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'feature')).toContain('feature')
})

test('a worktree with changes not committed is not closed, and says why', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()
  await writeFile(join(worktreesDir, 'feature', 'draft.md'), 'draft')

  await closeWorktree(screen, 'api · feature')

  await expect(screen.getByText('contains modified or untracked files', { exact: false })).toBeVisible()
  await expect(row(screen, 'api · feature')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature/draft.md')).toBe(true)
})

test('the repo row offers no close, and a worktree row offers no repo delete', async ({ app, screen }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()

  await expect(screen.getByRole('button', 'Options for api')).toBeHidden()
  await row(screen, 'api · feature').secondaryTap()
  await expect(screen.getByRole('menuitem', 'Close Worktree')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Delete Repo')).toBeHidden()
})

test('deleting a worktree from its three-dot menu, once its branch is typed, takes its checkout, its row and its branch', async ({
  app,
  screen,
  disk,
}) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()
  git(join(worktreesDir, 'feature'), 'commit', '--allow-empty', '-m', 'only on feature')

  await screen.getByRole('button', 'Options for api · feature').click()
  await screen.getByRole('menuitem', 'Delete Worktree').click()
  const confirm = screen.getByRole('dialog', 'Delete feature?')
  await expect(confirm.getByRole('button', 'Delete Worktree')).toBeDisabled()
  await confirm.getByLabel('Type feature to confirm').fill('feature')
  await confirm.getByRole('button', 'Delete Worktree').click()

  await expect(row(screen, 'api · feature')).toBeHidden()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature')).toBe(false)
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'feature')).toBe('')
})

test('closing the delete worktree dialog keeps the worktree and its branch', async ({ app, screen, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()

  await row(screen, 'api · feature').secondaryTap()
  await screen.getByRole('menuitem', 'Delete Worktree').click()
  await screen.getByRole('dialog', 'Delete feature?').getByRole('button', 'Close').click()

  await expect(row(screen, 'api · feature')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature/.git')).toBe(true)
  expect(git(join(repoDir, 'local'), 'branch', '--list', 'feature')).toContain('feature')
})

test('a terminal opened from a worktree starts in its checkout', async ({ app, screen, browser, disk }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()

  await terminalFrom(screen, 'api · feature')
  await screen.getByRole('tabpanel', 'Terminal · api · feature').click()
  await browser.keyboard.type('pwd > where.txt')
  await browser.keyboard.press('Enter')

  expect(await waitForFile(disk, 'projects/p/.brood/worktrees/api/feature/where.txt')).toMatch(/\/p\/\.brood\/worktrees\/api\/feature\n$/)
})

test('closing a worktree closes the terminals opened in it, and keeps the repo’s', async ({ app, screen }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()
  await terminalFrom(screen, 'api')
  await terminalFrom(screen, 'api · feature')

  await closeWorktree(screen, 'api · feature')

  await expect(row(screen, 'api · feature')).toBeHidden()
  await expect(screen.getByRole('tab', 'Terminal · api · feature')).toBeHidden()
  await expect(screen.getByRole('tab', 'Terminal · api')).toBeVisible()
})

test('a renamed project keeps every worktree working and open', async ({ app, screen, api }) => {
  await app.open('/')
  await newBranch(screen, 'feature')
  await expect(row(screen, 'api · feature')).toBeVisible()

  await api.request('PUT', '/api/projects', { from: 'p', to: 'q' })
  expect(git(join(repoDir, 'local'), 'status', '--porcelain')).toBe('')
  expect(git(join(worktreesDir, 'feature'), 'branch', '--show-current')).toBe('feature')
  await app.open('/')
  await expect(row(screen, 'api · feature')).toBeVisible()
})

test('a repo in an opened folder without .repos branches into the folder’s .brood/worktrees', async ({ app, screen, api, sandbox, disk }) => {
  const repo = join(sandbox.root, 'elsewhere', 'vault', 'br')
  await mkdir(repo, { recursive: true })
  git(repo, 'init', '-q', '-b', 'main')
  await writeFile(join(repo, 'README.md'), '# br\n')
  git(repo, 'add', 'README.md')
  git(repo, 'commit', '-q', '-m', 'first')
  await api.request('POST', '/api/projects/link', {
    path: join(sandbox.root, 'elsewhere', 'vault'),
  })
  await app.open('/')

  await newBranch(screen, 'feature')
  await expect(row(screen, 'br · feature')).toBeVisible()
  expect(await disk.exists('elsewhere/vault/.brood/worktrees/br/feature/.git')).toBe(true)
  expect(await disk.exists('elsewhere/vault/.repos')).toBe(false)
  expect(git(repo, 'branch', '--show-current')).toBe('main')
})
