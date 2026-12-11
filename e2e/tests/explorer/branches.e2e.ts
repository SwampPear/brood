import { execFileSync } from 'node:child_process'
import { chmod, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]
type Screen = Fixtures['screen']

const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name, { exact: true })

const git = (dir: string, ...args: string[]) =>
  execFileSync('git', ['-c', 'user.name=Shell', '-c', 'user.email=shell@example.com', ...args], {
    cwd: dir,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  }).trim()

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

async function deleteWorktree(screen: Screen, rowName: string) {
  await screen.getByRole('button', `Options for ${rowName}`).click()
  await screen.getByRole('menuitem', 'Remove Worktree').click()
}

test('a new branch gets a worktree in the project’s .brood/worktrees, shown under its repo in the sidebar with a branch icon, and chosen', async ({ app, screen, disk, browser }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')

  await expect(row(screen, 'feature')).toBeVisible()
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  const icons = await browser.evaluate(() =>
    ['api', 'main', 'feature'].map((name) => document.querySelector(`[role="treeitem"][aria-label="${name}"] svg path`)?.getAttribute('d')?.slice(0, 7)),
  )
  expect(icons).toEqual(['M4 10l8', 'M6 3v12', 'M6 3v12'])
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature/.git')).toBe(true)
  expect(await disk.exists('projects/p/.repos/api/feature')).toBe(false)
  expect(git(join(worktreesDir, 'feature'), 'branch', '--show-current')).toBe('feature')

  await writeFile(join(worktreesDir, 'feature', 'README.md'), '# api, on feature\n')
  await expect(row(screen, 'README.md').getByText('M', { exact: true })).toBeVisible()
  expect(git(repoDir, 'status', '--porcelain')).toBe('')
})

test('a worktree an agent makes in a terminal shows under its repo without a reload', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await expect(row(screen, 'main')).toBeVisible()

  git(repoDir, 'worktree', 'add', '-b', 'by-agent', join(worktreesDir, 'by-agent'))

  await expect(row(screen, 'by-agent')).toBeVisible()
  await row(screen, 'by-agent').click()
  await expect(row(screen, 'README.md')).toBeVisible()
})

test('a detached worktree made in a terminal is named for its folder under its repo', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await expect(row(screen, 'main')).toBeVisible()

  git(repoDir, 'worktree', 'add', '--detach', join(worktreesDir, 'spike'))
  git(repoDir, 'worktree', 'add', '--detach', join(worktreesDir, 'trial'))

  await expect(row(screen, 'spike')).toBeVisible()
  await expect(row(screen, 'trial')).toBeVisible()
  await expect(screen.getByRole('treeitem', 'detached')).toHaveCount(0)
})

test('a branch with a slash gets a folder with a dash, and keeps its name', async ({ app, screen, disk }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature/login')

  await expect(row(screen, 'feature/login')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature-login/.git')).toBe(true)
  expect(git(join(worktreesDir, 'feature-login'), 'branch', '--show-current')).toBe('feature/login')
})

test('the branch menu follows the tab on show, and a branch asked for from a worktree is still cut from the default branch', async ({
  app,
  screen,
}) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(row(screen, 'feature')).toBeVisible()
  await writeFile(join(worktreesDir, 'feature', 'plan.md'), '# plan\n')
  git(join(worktreesDir, 'feature'), 'add', 'plan.md')
  git(join(worktreesDir, 'feature'), 'commit', '-m', 'plan')

  await row(screen, 'plan.md').click()
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  await newBranch(screen, 'feature-child', 'feature')
  await expect(row(screen, 'feature-child')).toBeVisible()
  expect(git(join(worktreesDir, 'feature-child'), 'rev-parse', 'HEAD')).toBe(git(repoDir, 'rev-parse', 'main'))
  expect(git(join(worktreesDir, 'feature-child'), 'log', '--format=%s')).not.toContain('plan')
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
  expect(git(repoDir, 'branch', '--list', 'bad..name')).toBe('')
})

test('a new branch whose folder is already taken is refused in the dialog', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature/login')
  await expect(row(screen, 'feature/login')).toBeVisible()
  const prompt = await askForBranch(screen, 'feature-login', 'feature/login')

  await expect(prompt.getByRole('alert')).toContainText('already taken')
  expect(git(repoDir, 'branch', '--list', 'feature-login')).toBe('')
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
  expect(git(repoDir, 'branch', '--list', 'feature')).toBe('')
})

test('a branch opened from the menu shows under its repo, each checkout with its own files', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  git(repoDir, 'worktree', 'add', '-b', 'from-shell', join(worktreesDir, 'from-shell'))
  await writeFile(join(worktreesDir, 'from-shell', 'only-here.md'), '# only on from-shell\n')

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'from-shell').click()
  await expect(row(screen, 'from-shell')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'only-here.md')).toBeVisible()
  await expect(screen.getByRole('treeitem', 'README.md')).toHaveCount(1)

  await row(screen, 'main').click()
  await expect(screen.getByRole('treeitem', 'README.md')).toHaveCount(2)
  await expect(screen.getByRole('treeitem', 'only-here.md')).toHaveCount(1)

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'from-shell').click()
  await expect(screen.getByRole('treeitem', 'from-shell')).toHaveCount(1)
})

test('every checkout sits under its repo’s row by its branch alone, the default branch’s first', async ({
  app,
  screen,
}) => {
  git(repoDir, 'switch', '-c', 'work')
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature', 'work')
  await expect(row(screen, 'feature')).toBeVisible()

  await screen.getByRole('button', 'Branch feature').click()
  await screen.getByRole('menuitemradio', 'main').click()
  await expect(row(screen, 'api')).toHaveCount(1)
  await expect(row(screen, 'main')).toBeVisible()

  const names = await Promise.all((await screen.getByRole('treeitem').all()).map((one) => one.getAttribute('aria-label')))
  expect(names.slice(names.indexOf('api'))).toEqual(['api', 'main', 'README.md', 'work', 'feature'])
})

test('the branch menu lists checkouts and bare branches in one list, with no headings', async ({ app, screen }) => {
  await app.open('/')
  git(repoDir, 'branch', 'bare')

  await screen.getByRole('button', 'Branch main').click()
  await expect(screen.getByRole('menuitemradio', 'main')).toBeVisible()
  await expect(screen.getByRole('menuitemradio', 'bare')).toBeVisible()
  await expect(screen.getByText('CHECKOUTS')).toBeHidden()
  await expect(screen.getByText('BRANCHES')).toBeHidden()
})

test('the branch menu lists only local branches, not those only on origin', async ({ app, screen }) => {
  await app.open('/')
  git(repoDir, 'branch', 'bare')
  git(repoDir, 'update-ref', 'refs/remotes/origin/only-on-origin', 'HEAD')

  await screen.getByRole('button', 'Branch main').click()
  await expect(screen.getByRole('menuitemradio', 'bare')).toBeVisible()
  await expect(screen.getByRole('menuitemradio', /only-on-origin/)).toHaveCount(0)
})

test('the sidebar menu of a repo and of a worktree offers no terminal', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  for (const name of ['api', 'feature']) {
    await row(screen, name).secondaryTap()
    await expect(screen.getByRole('menuitem').first()).toBeVisible()
    await expect(screen.getByRole('menuitem', 'New Terminal Here')).toHaveCount(0)
    await screen.getByRole('menuitem').first().press('Escape')
  }
})

test('the branch menu offers no way to remove a checkout', async ({ app, screen, disk }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(row(screen, 'feature')).toBeVisible()

  await screen.getByRole('button', 'Branch feature').click()
  await expect(screen.getByRole('menuitem', 'New Branch')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Remove a checkout')).toBeHidden()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature/.git')).toBe(true)
})

test('deleting a worktree from its three-dot menu takes its checkout and its row at once, with no confirmation, and keeps its branch', async ({
  app,
  screen,
  disk,
}) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(row(screen, 'feature')).toBeVisible()

  await deleteWorktree(screen, 'feature')

  await expect(screen.getByRole('dialog')).toBeHidden()
  await expect(row(screen, 'feature')).toBeHidden()
  await expect(row(screen, 'api')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature')).toBe(false)
  expect(git(repoDir, 'branch', '--list', 'feature')).toContain('feature')
})

test('a worktree with changes not committed is not deleted, and says why', async ({ app, screen, disk }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(row(screen, 'feature')).toBeVisible()
  await writeFile(join(worktreesDir, 'feature', 'draft.md'), 'draft')

  await deleteWorktree(screen, 'feature')

  await expect(screen.getByText('contains modified or untracked files', { exact: false })).toBeVisible()
  await expect(row(screen, 'feature')).toBeVisible()
  expect(await disk.exists('projects/p/.brood/worktrees/api/feature/draft.md')).toBe(true)
})

test('a worktree made outside the project is not deleted, says why, and stays in the sidebar', async ({ app, screen, sandbox }) => {
  const afar = join(sandbox.projectsDir, '..', 'afar')
  git(repoDir, 'worktree', 'add', '-b', 'afar', afar)
  await app.open('/')
  await row(screen, 'api').click()
  await expect(row(screen, 'afar')).toBeVisible()

  await deleteWorktree(screen, 'afar')

  await expect(screen.getByText('was made outside the project', { exact: false })).toBeVisible()
  await expect(row(screen, 'afar')).toBeVisible()
  expect(git(afar, 'branch', '--show-current')).toBe('afar')
})

test('a worktree brood cannot read is left out of the sidebar, and the rest of the repo still shows', async ({ app, screen, sandbox }) => {
  const shut = join(sandbox.projectsDir, '..', 'shut')
  git(repoDir, 'worktree', 'add', '-b', 'shut', shut)
  await chmod(shut, 0o100)
  try {
    await app.open('/')
    await row(screen, 'api').click()
    await expect(row(screen, 'main')).toBeVisible()
    await expect(row(screen, 'shut')).toHaveCount(0)
  } finally {
    await chmod(shut, 0o755)
  }
})

test('a worktree removed in a terminal leaves its terminal running and its tab in the strip to close', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await row(screen, 'main').click()
  await screen.getByRole('treeitem', 'README.md', { exact: true }).first().click()
  await row(screen, 'feature').click()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')

  git(repoDir, 'worktree', 'remove', join(worktreesDir, 'feature'))

  await expect(row(screen, 'feature')).toBeHidden()
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')
  await row(screen, 'main').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toBeVisible()

  await screen.getByRole('tab', 'Terminal · feature').secondaryTap()
  await screen.getByRole('menuitem', 'Close').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveCount(0)
  await expect(screen.getByRole('tab', 'README')).toHaveAttribute('aria-selected', 'true')
})

test('a tab picked while its worktree is on another branch is on show in that worktree once the branch comes back, even after another tab closes', async ({
  app,
  screen,
}) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  const terminal = screen.getByRole('tab', 'Terminal · feature')
  await row(screen, 'main').click()
  await screen.getByRole('treeitem', 'README.md', { exact: true }).first().click()
  await expect(screen.getByRole('tab', 'README')).toHaveAttribute('aria-selected', 'true')
  await expect(terminal).toHaveCount(0)

  git(join(worktreesDir, 'feature'), 'switch', '-c', 'aside')
  await expect(row(screen, 'aside')).toBeVisible()
  await terminal.click()
  await expect(terminal).toHaveAttribute('aria-selected', 'true')
  await screen.getByRole('button', 'Close README').click()
  await expect(screen.getByRole('tab', 'README')).toHaveCount(0)
  await expect(terminal).toHaveAttribute('aria-selected', 'true')

  git(join(worktreesDir, 'feature'), 'switch', 'feature')
  await expect(row(screen, 'aside')).toBeHidden()
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  await expect(terminal).toHaveAttribute('aria-selected', 'true')
})

test('closing a tab beside a stray tab from another repo hands the strip to the next tab of its own checkout', async ({
  app,
  screen,
  api,
  sandbox,
}) => {
  await api.request('POST', '/api/repos', { name: 'web', git: 'local' })
  const siteDir = join(sandbox.projectsDir, 'p', '.brood', 'worktrees', 'web', 'site')
  git(join(sandbox.projectsDir, 'p', '.repos', 'web'), 'worktree', 'add', '-b', 'site', siteDir)
  await writeFile(join(repoDir, 'notes.md'), 'notes\n')
  await app.open('/')
  await row(screen, 'api').click()
  await row(screen, 'main').click()
  await row(screen, 'README.md').click()

  await row(screen, 'web').click()
  await row(screen, 'site').click()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  const stray = screen.getByRole('tab', 'Terminal · site')
  await expect(stray).toHaveAttribute('aria-selected', 'true')
  git(siteDir, 'switch', '-c', 'aside')
  await expect(row(screen, 'aside')).toBeVisible()

  await row(screen, 'notes.md').click()
  await expect(screen.getByRole('tab', 'notes')).toHaveAttribute('aria-selected', 'true')
  await screen.getByRole('tab', 'README').click()
  await screen.getByRole('button', 'Close README').click()

  await expect(screen.getByRole('tab', 'notes')).toHaveAttribute('aria-selected', 'true')
  await expect(stray).toBeVisible()
  await expect(stray).toHaveAttribute('aria-selected', 'false')
})

test('deleting the worktree on show hands the strip to its repo’s own checkout, with the tab on show there', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(row(screen, 'feature')).toHaveAttribute('aria-expanded', 'true')
  await row(screen, 'main').click()
  await screen.getByRole('treeitem', 'README.md', { exact: true }).first().click()
  await expect(screen.getByRole('treeitem', 'README.md', { exact: true })).toHaveCount(2)
  await screen.getByRole('treeitem', 'README.md', { exact: true }).last().click()
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()

  await deleteWorktree(screen, 'feature')

  await expect(row(screen, 'feature')).toBeHidden()
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  await expect(screen.getByRole('tab', 'README')).toHaveCount(1)
  await expect(screen.getByRole('tab', 'README')).toHaveAttribute('aria-selected', 'true')
})

test('a worktree row offers Remove Worktree alone, not marked as danger, and no repo settings', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(row(screen, 'feature')).toBeVisible()

  await expect(screen.getByRole('button', 'Options for api')).toBeHidden()
  await row(screen, 'feature').secondaryTap()
  await expect(screen.getByRole('menuitem', 'Remove Worktree')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Remove Worktree')).not.toHaveAttribute('data-danger')
  await expect(screen.getByRole('menuitem', 'Close Worktree')).toHaveCount(0)
  await expect(screen.getByRole('menuitem', 'Repo Settings')).toBeHidden()
})

test('a renamed project moves its folder and keeps every worktree working and open', async ({ app, screen, api, sandbox }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(row(screen, 'feature')).toBeVisible()

  await api.request('PUT', '/api/projects', { from: 'p', to: 'q' })
  const moved = join(sandbox.projectsDir, 'q')
  expect(git(join(moved, '.repos', 'api'), 'status', '--porcelain')).toBe('')
  expect(git(join(moved, '.brood', 'worktrees', 'api', 'feature'), 'branch', '--show-current')).toBe('feature')
  await app.open('/')
  await row(screen, 'api').click()
  await expect(row(screen, 'feature')).toBeVisible()
})

test('renaming a project from its settings works with one of its worktree folders gone from disk', async ({ app, screen, api, sandbox }) => {
  await api.request('POST', '/api/branches', { root: 'repo:api', name: 'feature' })
  await api.request('POST', '/api/branches', { root: 'repo:api', name: 'gone' })
  await rm(join(worktreesDir, 'gone'), { recursive: true, force: true })
  await app.open('/')

  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Settings').tap()
  const settings = screen.getByRole('tabpanel', 'Project')
  await settings.getByLabel('Name').fill('q')
  await settings.getByRole('button', 'Rename').tap()
  await expect(settings.getByText(join(sandbox.projectsDir, 'q'))).toBeVisible()
  await expect(settings.getByRole('alert')).toHaveCount(0)
  expect(git(join(sandbox.projectsDir, 'q', '.brood', 'worktrees', 'api', 'feature'), 'branch', '--show-current')).toBe('feature')
})

async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path))) {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}

async function runInTab(screen: Screen, browser: Fixtures['browser'], tab: string, line: string) {
  await screen.getByRole('tabpanel', tab).click()
  await browser.keyboard.type(line)
  await browser.keyboard.press('Enter')
}

test('the tab strip shows the tabs of the checkout chosen last, and goes back to the one on show in each', async ({ app, screen, browser }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')

  await row(screen, 'main').click()
  await screen.getByRole('treeitem', 'README.md', { exact: true }).first().click()
  await expect(screen.getByRole('tab', 'README')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveCount(0)
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()

  await row(screen, 'feature').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'README')).toHaveCount(0)
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()

  await browser.reload()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'README')).toHaveCount(0)
})

test('choosing a branch from the branch menu puts that checkout’s tabs in the strip, with the one on show there', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await row(screen, 'main').click()
  await screen.getByRole('treeitem', 'README.md', { exact: true }).first().click()
  await expect(screen.getByRole('tab', 'README')).toHaveAttribute('aria-selected', 'true')

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'feature').click()
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  await expect(screen.getByRole('tab', 'README')).toHaveCount(0)
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')

  await screen.getByRole('button', 'Branch feature').click()
  await screen.getByRole('menuitemradio', 'main').click()
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  await expect(screen.getByRole('tab', 'README')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveCount(0)

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'feature').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'README')).toHaveCount(0)
})

test('choosing a branch from the branch menu opens its checkout in the sidebar and folds the one open before', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await writeFile(join(worktreesDir, 'feature', 'only-here.md'), '# only on feature\n')
  await expect(row(screen, 'only-here.md')).toBeVisible()
  await expect(row(screen, 'main')).toHaveAttribute('aria-expanded', 'false')

  await screen.getByRole('button', 'Branch feature').click()
  await screen.getByRole('menuitemradio', 'main').click()
  await expect(row(screen, 'main')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'main')).toHaveAttribute('data-cursor', 'true')
  await expect(row(screen, 'api')).not.toHaveAttribute('data-cursor', 'true')
  await expect(row(screen, 'feature')).toHaveAttribute('aria-expanded', 'false')
  await expect(screen.getByRole('treeitem', 'only-here.md')).toHaveCount(0)
  await expect(screen.getByRole('treeitem', 'README.md')).toHaveCount(1)

  await screen.getByRole('button', 'Branch main').click()
  await screen.getByRole('menuitemradio', 'feature').click()
  await expect(row(screen, 'feature')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'feature')).toHaveAttribute('data-cursor', 'true')
  await expect(row(screen, 'main')).toHaveAttribute('aria-expanded', 'false')
  await expect(row(screen, 'only-here.md')).toBeVisible()
})

test('a terminal opened with no tab on show runs in the checkout the branch button offers, and lights that checkout’s row alone', async ({
  app,
  screen,
  browser,
  disk,
}) => {
  await app.open('/')
  await row(screen, 'api').click()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()

  await runInTab(screen, browser, 'Terminal', 'pwd > ../../where.txt')
  expect(await waitForFile(disk, 'projects/p/where.txt')).toMatch(/\/p\/\.repos\/api\n$/)
  await expect(row(screen, 'main').getByRole('img', '1 idle')).toBeVisible()
  await expect(row(screen, 'api').getByRole('img')).toHaveCount(0)
})

test('a terminal opened beside a worktree’s tab runs in the worktree, and goes when the worktree is deleted', async ({
  app,
  screen,
  browser,
  disk,
}) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await row(screen, 'README.md').click()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()

  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')
  await runInTab(screen, browser, 'Terminal · feature', 'pwd > ../../../../where.txt')
  expect(await waitForFile(disk, 'projects/p/where.txt')).toMatch(/\/p\/\.brood\/worktrees\/api\/feature\n$/)

  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveCount(2)

  await deleteWorktree(screen, 'feature')
  await expect(row(screen, 'feature')).toBeHidden()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveCount(0)
  await expect(screen.getByRole('tab', 'README')).toHaveCount(0)
})

test('a worktree’s row shows what its terminals are doing: waiting after a bell, working while output flows, idle once it stops', async ({
  app,
  screen,
  browser,
}) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await row(screen, 'README.md').click()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  const worktree = row(screen, 'feature')
  const tab = screen.getByRole('tab', 'Terminal · feature')
  await expect(worktree.getByRole('img', '1 idle')).toBeVisible()

  await runInTab(screen, browser, 'Terminal · feature', "sleep 0.5; printf 'needs you\\a\\n'")
  await expect(worktree.getByRole('img', '1 waiting')).toBeVisible()
  await expect(tab.getByRole('img', 'waiting')).toBeVisible()

  await runInTab(screen, browser, 'Terminal · feature', 'for i in $(seq 30); do echo spinning; sleep 0.1; done')
  await expect(worktree.getByRole('img', '1 working')).toBeVisible()
  await expect(worktree.getByRole('img', '1 idle')).toBeVisible({
    timeout: 10_000,
  })
  await expect(row(screen, 'api').getByRole('img')).toHaveCount(0)
})

test('a terminal closed while waiting leaves no red behind for the next one under its name', async ({ app, screen, browser }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await row(screen, 'README.md').click()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await runInTab(screen, browser, 'Terminal · feature', "sleep 0.5; printf 'needs you\\a\\n'")
  await expect(row(screen, 'feature').getByRole('img', '1 waiting')).toBeVisible()

  await screen.getByRole('button', 'Close Terminal · feature').click()
  await expect(row(screen, 'feature').getByRole('img')).toHaveCount(0)
  await row(screen, 'README.md').click()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(screen.getByRole('tab', 'Terminal · feature').getByRole('img', 'idle')).toBeVisible()
  await expect(row(screen, 'feature').getByRole('img', '1 idle')).toBeVisible()
})

async function runInPanel(screen: Screen, browser: Fixtures['browser'], line: string) {
  await screen.getByRole('region', 'Terminal panel').click()
  await browser.keyboard.type(line)
  await browser.keyboard.press('Enter')
}

test('the bottom terminal belongs to the checkout chosen: each has a shell of its own in its own folder, kept while another is on show', async ({
  app,
  screen,
  browser,
  disk,
}) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  const panel = screen.getByRole('region', 'Terminal panel')

  await browser.keyboard.press('Meta+j')
  await expect(panel).toBeVisible()
  await runInPanel(screen, browser, 'export MARK=feature-panel; pwd > ../../../../feature.txt')
  expect(await waitForFile(disk, 'projects/p/feature.txt')).toMatch(/\/p\/\.brood\/worktrees\/api\/feature\n$/)
  await expect(row(screen, 'feature').getByRole('img', '1 idle')).toBeVisible()
  await expect(row(screen, 'main').getByRole('img')).toHaveCount(0)

  await row(screen, 'main').click()
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  await expect(panel).toBeHidden()

  await browser.keyboard.press('Meta+j')
  await expect(panel).toBeVisible()
  await runInPanel(screen, browser, 'echo "main:$MARK" > ../../main.txt; pwd >> ../../main.txt')
  expect(await waitForFile(disk, 'projects/p/main.txt')).toMatch(/^main:\n.*\/p\/\.repos\/api\n$/)

  await row(screen, 'feature').click()
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  await expect(panel).toBeVisible()
  await runInPanel(screen, browser, 'echo "$MARK" > ../../../../back.txt')
  expect(await waitForFile(disk, 'projects/p/back.txt')).toBe('feature-panel\n')
})

test('deleting a worktree ends its bottom terminal’s shell and leaves the other checkouts’ panels', async ({ app, screen, browser, api, disk }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await browser.keyboard.press('Meta+j')
  const panel = screen.getByRole('region', 'Terminal panel')
  await runInPanel(screen, browser, 'export MARK=main-panel')
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  await expect(panel).toBeHidden()
  await browser.keyboard.press('Meta+j')
  await runInPanel(screen, browser, 'pwd > ../../../../feature.txt')
  await waitForFile(disk, 'projects/p/feature.txt')
  const sessions = async () =>
    ((await api.request('GET', '/api/terminals')) as { terminals: { session: string }[] }).terminals.map((one) => one.session)
  const featurePanel = await browser.evaluate(() => JSON.parse(localStorage.getItem('brood.terminal.panels') ?? '{}').p['repo:api:feature'] as string)
  expect(await sessions()).toContain(featurePanel)

  await deleteWorktree(screen, 'feature')

  await expect(row(screen, 'feature')).toBeHidden()
  await expect.poll(sessions).not.toContain(featurePanel)
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  await expect(panel).toBeVisible()
  await runInPanel(screen, browser, 'echo "$MARK" > ../../main.txt')
  expect(await waitForFile(disk, 'projects/p/main.txt')).toBe('main-panel\n')
})

test('deleting a repo ends the terminals and bottom terminals of its worktrees too', async ({ app, screen, browser, api, disk }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await newBranch(screen, 'feature')
  await expect(screen.getByRole('button', 'Branch feature')).toBeVisible()
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(screen.getByRole('tab', 'Terminal · feature')).toHaveAttribute('aria-selected', 'true')
  await browser.keyboard.press('Meta+j')
  await runInPanel(screen, browser, 'pwd > ../../../../feature.txt')
  await waitForFile(disk, 'projects/p/feature.txt')
  const sessions = async () =>
    ((await api.request('GET', '/api/terminals')) as { terminals: { session: string }[] }).terminals.map((one) => one.session)
  const featurePanel = await browser.evaluate(() => JSON.parse(localStorage.getItem('brood.terminal.panels') ?? '{}').p['repo:api:feature'] as string)
  await expect.poll(sessions).toEqual(expect.arrayContaining(['terminal:1', featurePanel]))

  await row(screen, 'api').secondaryTap()
  await screen.getByRole('menuitem', 'Repo Settings').click()
  await screen.getByRole('tabpanel', 'api').getByRole('button', 'Delete Repo').click()
  const confirm = screen.getByRole('dialog', 'Delete api?')
  await confirm.getByLabel('Type api to confirm').fill('api')
  await confirm.getByRole('button', 'Delete Repo').click()

  await expect(screen.getByRole('tab', 'api')).toBeHidden()
  await expect.poll(sessions).toEqual([])
  expect(await browser.evaluate(() => JSON.parse(localStorage.getItem('brood.terminal.panels') ?? '{}').p ?? {})).toEqual({})
})
