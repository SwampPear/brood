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
  await expect(row(screen, 'README.md')).toBeVisible()
  expect(await disk.exists('home/p/.repos/api/local/.git')).toBe(true)
  expect(git(join(sandbox.homeDir, 'p', '.repos', 'api', 'local'), 'log', '--format=%an %s')).toBe('Tester brood: create repo api')
})

test('a plain folder repo has no repository', async ({ app, screen, disk }) => {
  await app.open('/')
  const dialog = await openNewRepo(screen)
  await dialog.getByRole('textbox', 'Name').fill('docs')
  await dialog.getByRole('radio', 'Plain folder').check()
  await dialog.getByRole('button', 'Create Repo').click()

  await expect(row(screen, 'docs')).toBeVisible()
  expect(await disk.list('home/p/.repos/docs/local')).toEqual(['README.md'])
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
  await expect(row(screen, 'guide.md')).toBeVisible()
})

test('a remote that cannot be read is refused in the dialog and leaves nothing behind', async ({ app, screen, disk, sandbox }) => {
  await app.open('/')
  const dialog = await openNewRepo(screen)
  await dialog.getByRole('textbox', 'Name').fill('web')
  await dialog.getByRole('radio', 'Clone a remote').check()
  await dialog.getByRole('textbox', 'Remote URL').fill(join(sandbox.root, 'missing.git'))
  await dialog.getByRole('button', 'Create Repo').click()

  await expect(dialog.getByRole('alert')).toContainText('git ls-remote failed')
  expect(await disk.exists('home/p/.repos/web')).toBe(false)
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
  await writeFile(join(sandbox.homeDir, 'p', 'plan.md'), '# plan\n')
  await app.open('/')

  await expect(row(screen, 'plan.md')).toBeVisible()
  const names = await Promise.all((await screen.getByRole('treeitem').all()).map((one) => one.getAttribute('aria-label')))
  expect(names).toEqual(['plan.md', 'api'])

  await screen.getByRole('tree').secondaryTap()
  await screen.getByRole('menuitem', 'New Folder').click()
  await expect.poll(() => disk.exists('home/p/untitled')).toBe(true)
})

test('a home project from before .repos has its folders moved into .repos when opened', async ({ app, screen, api, disk, sandbox }) => {
  await mkdir(join(sandbox.homeDir, 'old', 'api'), { recursive: true })
  await writeFile(join(sandbox.homeDir, 'old', 'api', 'README.md'), '# api\n')
  await api.request('POST', '/api/projects/open', { name: 'old' })
  await app.open('/')

  await expect(row(screen, 'api')).toBeVisible()
  expect(await disk.exists('home/old/.repos/api/local/README.md')).toBe(true)
  expect(await disk.exists('home/old/api')).toBe(false)
})

test('a linked folder from before .repos is shown as it stands and nothing in it moves', async ({ app, screen, disk, sandbox }) => {
  const vault = join(sandbox.root, 'vault')
  await mkdir(join(vault, 'api'), { recursive: true })
  await writeFile(sandbox.chosenFolder, vault)
  await app.open('/')
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Open Project').tap()

  await expect(row(screen, 'api')).toBeVisible()
  await expect(row(screen, 'vault')).toBeHidden()
  expect(await disk.list('vault')).toEqual(['.brood', 'api'])
})
