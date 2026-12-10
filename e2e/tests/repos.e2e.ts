import { execFileSync } from 'node:child_process'
import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Screen = Parameters<Parameters<typeof test>[1]>[0]['screen']

const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name)

async function openNewRepo(screen: Screen) {
  await screen.getByRole('tree').secondaryTap()
  await screen.getByRole('menuitem', 'New Repo').click()
  return screen.getByRole('dialog', 'New Repo')
}

const git = (dir: string, ...args: string[]) =>
  execFileSync('git', args, {
    cwd: dir,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  }).trim()

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
})

test('a new repository made in the sidebar lands in .repos with one commit', async ({ app, screen, disk, sandbox }) => {
  await app.open('/')
  const dialog = await openNewRepo(screen)
  await dialog.getByRole('textbox', 'Name').fill('api')
  await expect(dialog.getByRole('radio', 'New repository')).toBeChecked()
  await dialog.getByRole('button', 'Create Repo').click()

  await expect(dialog).toBeHidden()
  await row(screen, 'api').click()
  await row(screen, 'main').click()
  await expect(row(screen, 'README.md')).toBeVisible()
  expect(await disk.exists('projects/p/.repos/api/.git')).toBe(true)
  expect(git(join(sandbox.projectsDir, 'p', '.repos', 'api'), 'log', '--format=%an %s')).toBe('Tester brood: create repo api')
})

test('a plain folder repo has no repository', async ({ app, screen, disk }) => {
  await app.open('/')
  const dialog = await openNewRepo(screen)
  await dialog.getByRole('textbox', 'Name').fill('docs')
  await dialog.getByRole('radio', 'Plain folder').check()
  await dialog.getByRole('button', 'Create Repo').click()

  await expect(row(screen, 'docs')).toBeVisible()
  expect(await disk.list('projects/p/.repos/docs')).toEqual(['README.md'])
})

test('a remote is cloned into the new repo', async ({ app, screen, sandbox }) => {
  const remote = join(sandbox.root, 'remote.git')
  const seed = join(sandbox.root, 'seed')
  git(sandbox.root, 'init', '--bare', '-b', 'main', remote)
  git(sandbox.root, 'clone', remote, seed)
  await writeFile(join(seed, 'guide.md'), '# guide\n')
  git(seed, 'add', 'guide.md')
  git(seed, '-c', 'user.name=Seed', '-c', 'user.email=seed@example.com', 'commit', '-m', 'guide')
  git(seed, 'push', 'origin', 'HEAD:main')

  await app.open('/')
  const dialog = await openNewRepo(screen)
  await dialog.getByRole('textbox', 'Name').fill('web')
  await dialog.getByRole('radio', 'Clone a remote').check()
  await dialog.getByRole('textbox', 'Remote URL').fill(remote)
  await dialog.getByRole('button', 'Create Repo').click()

  await row(screen, 'web').click()
  await row(screen, 'main').click()
  await expect(row(screen, 'guide.md')).toBeVisible()
})

test('the branch a remote is cloned on becomes the repo’s default branch', async ({ app, screen, disk, sandbox }) => {
  const remote = join(sandbox.root, 'remote.git')
  const seed = join(sandbox.root, 'seed')
  git(sandbox.root, 'init', '--bare', '-b', 'prod', remote)
  git(sandbox.root, 'clone', remote, seed)
  git(seed, '-c', 'user.name=Seed', '-c', 'user.email=seed@example.com', 'commit', '--allow-empty', '-m', 'start')
  git(seed, 'push', 'origin', 'HEAD:prod', 'HEAD:dev')

  await app.open('/')
  const dialog = await openNewRepo(screen)
  await dialog.getByRole('textbox', 'Name').fill('web')
  await dialog.getByRole('radio', 'Clone a remote').check()
  await dialog.getByRole('textbox', 'Remote URL').fill(remote)
  await dialog.getByRole('textbox', 'Default Branch').fill('dev')
  await dialog.getByRole('button', 'Create Repo').click()

  await expect(dialog).toBeHidden()
  await row(screen, 'web').secondaryTap()
  await screen.getByRole('menuitem', 'Repo Settings').click()
  await expect(screen.getByRole('tabpanel', 'web').getByRole('button', 'Default Branch')).toHaveText('dev')
  await expect
    .poll(async () => (await disk.readJson<{ repos?: Record<string, { defaultBranch: string }> }>('userData/config.json')).repos)
    .toEqual({ [`${join(sandbox.projectsDir, 'p')}#web`]: { defaultBranch: 'dev' } })
})

test('a remote that cannot be read is refused in the dialog and leaves nothing behind', async ({ app, screen, disk, sandbox }) => {
  await app.open('/')
  const dialog = await openNewRepo(screen)
  await dialog.getByRole('textbox', 'Name').fill('web')
  await dialog.getByRole('radio', 'Clone a remote').check()
  await dialog.getByRole('textbox', 'Remote URL').fill(join(sandbox.root, 'missing.git'))
  await dialog.getByRole('button', 'Create Repo').click()

  await expect(dialog.getByRole('alert')).toContainText('git ls-remote failed')
  expect(await disk.exists('projects/p/.repos/web')).toBe(false)
})

test('without a git identity a new repository is refused with what to set', async ({ app, screen, sandbox }) => {
  await writeFile(sandbox.gitConfig, '')
  await app.open('/')
  const dialog = await openNewRepo(screen)
  await dialog.getByRole('textbox', 'Name').fill('api')
  await dialog.getByRole('button', 'Create Repo').click()

  await expect(dialog.getByRole('alert')).toContainText('git config --global user.name')
})

test('the project keeps notes of its own above its repos', async ({ app, screen, api, sandbox, disk }) => {
  await api.createRepo('api')
  await writeFile(join(sandbox.projectsDir, 'p', 'plan.md'), '# plan\n')
  await app.open('/')

  await expect(row(screen, 'plan.md')).toBeVisible()
  const names = await Promise.all((await screen.getByRole('treeitem').all()).map((one) => one.getAttribute('aria-label')))
  expect(names).toEqual(['plan.md', 'api'])

  await screen.getByRole('tree').secondaryTap()
  await screen.getByRole('menuitem', 'New Folder').click()
  await expect.poll(() => disk.exists('projects/p/untitled')).toBe(true)
})

test('a project whose repos are kept in .repos/<repo>/local is moved into .repos/<repo>, its worktrees into .brood/worktrees, when opened', async ({
  app,
  screen,
  disk,
  sandbox,
}) => {
  const vault = join(sandbox.projectsDir, 'vault')
  const old = join(vault, '.repos', 'api', 'local')
  await mkdir(old, { recursive: true })
  await writeFile(join(old, 'README.md'), '# api\n')
  git(old, 'init', '-q', '-b', 'main')
  git(old, 'add', 'README.md')
  git(old, '-c', 'user.name=Shell', '-c', 'user.email=shell@example.com', 'commit', '-q', '-m', 'first')
  git(old, 'worktree', 'add', '-q', '-b', 'feature', join(vault, '.repos', 'api', 'feature'))
  await writeFile(sandbox.chosenFolder, vault)
  await app.open('/')
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Select Project').tap()
  await screen.getByRole('menuitem', 'Open Project').tap()

  await expect(row(screen, 'api')).toBeVisible()
  expect(await disk.list('projects/vault/.repos/api')).toEqual(['.git', 'README.md'])
  expect(git(join(vault, '.brood', 'worktrees', 'api', 'feature'), 'branch', '--show-current')).toBe('feature')
  expect(git(join(vault, '.repos', 'api'), 'worktree', 'list', '--porcelain')).not.toContain('prunable')
})
