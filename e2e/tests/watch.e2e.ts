import { mkdir, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Screen = Parameters<Parameters<typeof test>[1]>[0]['screen']

const row = (screen: Screen, name: string) => screen.getByRole('treeitem', name)

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.createRepo('api')
})

test('a note written to disk outside the app shows up, and goes when it is deleted', async ({ app, screen, sandbox }) => {
  await app.open('/')
  await expect(row(screen, 'api')).toBeVisible()

  const note = join(sandbox.profileDir('tester'), 'p', 'outside.md')
  await writeFile(note, '# written elsewhere\n')
  await expect(row(screen, 'outside.md')).toBeVisible()

  await rm(note)
  await expect(row(screen, 'outside.md')).toBeHidden()
})

test('a file written into a repo shows up in that repo', async ({ app, screen, sandbox }) => {
  await app.open('/')
  await row(screen, 'api').click()
  await expect(row(screen, 'README.md')).toBeVisible()

  await mkdir(join(sandbox.profileDir('tester'), 'p', '.repos', 'api', 'docs'))
  await writeFile(join(sandbox.profileDir('tester'), 'p', '.repos', 'api', 'docs', 'guide.md'), '# guide\n')
  await expect(row(screen, 'docs')).toBeVisible()
  await row(screen, 'docs').click()
  await expect(row(screen, 'guide.md')).toBeVisible()
})

test('a repo made on disk outside the app shows up', async ({ app, screen, sandbox }) => {
  await app.open('/')
  await expect(row(screen, 'api')).toBeVisible()

  await mkdir(join(sandbox.profileDir('tester'), 'p', '.repos', 'web'), {
    recursive: true,
  })
  await expect(row(screen, 'web')).toBeVisible()
})
