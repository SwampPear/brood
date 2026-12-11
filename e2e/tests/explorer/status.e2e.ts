import { execFileSync } from 'node:child_process'
import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

type Screen = Parameters<Parameters<typeof test>[1]>[0]['screen']

const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name)

const git = (dir: string, ...args: string[]) =>
  execFileSync('git', ['-c', 'user.name=Shell', '-c', 'user.email=shell@example.com', ...args], {
    cwd: dir,
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'pipe'],
  })

let checkout = ''

test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })
  checkout = join(sandbox.projectsDir, 'p', '.repos', 'api')
})

test('editing a committed file marks it M, and committing it in a shell clears the mark', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await row(screen, 'main').click()
  await expect(row(screen, 'README.md')).toBeVisible()
  await expect(row(screen, 'README.md').getByText('M', { exact: true })).toBeHidden()

  await writeFile(join(checkout, 'README.md'), '# api, edited\n')
  await expect(row(screen, 'README.md').getByText('M', { exact: true })).toBeVisible()
  await expect(row(screen, 'api').getByText('1', { exact: true })).toBeHidden()

  git(checkout, 'commit', '-am', 'edit')
  await expect(row(screen, 'README.md').getByText('M', { exact: true })).toBeHidden()
  await expect(row(screen, 'api').getByText('1', { exact: true })).toBeHidden()
})

test('a new file is marked A and the folder holding it gets a dot', async ({ app, screen }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await row(screen, 'main').click()

  await mkdir(join(checkout, 'docs'))
  await writeFile(join(checkout, 'docs', 'guide.md'), '# guide\n')
  await expect(row(screen, 'docs').getByRole('img', 'changes inside')).toBeVisible()
  await row(screen, 'docs').click()
  await expect(row(screen, 'guide.md').getByText('A', { exact: true })).toBeVisible()
})

test('a folder git ignores is left out and an ignored file is drawn faintly', async ({ app, screen }) => {
  await writeFile(join(checkout, '.gitignore'), 'node_modules/\n*.local\n')
  await mkdir(join(checkout, 'node_modules', 'left-pad'), { recursive: true })
  await writeFile(join(checkout, 'secrets.local'), 'x\n')
  await app.open('/')
  await row(screen, 'api').click()
  await row(screen, 'main').click()

  await expect(row(screen, 'secrets.local')).toBeVisible()
  await expect(row(screen, 'secrets.local')).toHaveAttribute('data-ignored', 'true')
  await expect(row(screen, 'node_modules')).toBeHidden()
})
