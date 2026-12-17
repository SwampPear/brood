import { expect } from 'e2e'
import { mkdir, rename, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { row, seedProject } from '../fixtures/helpers.ts'

test('a file made on disk appears and one removed goes', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'first.md': 'x' })
  await app.open('/')
  await expect(row(screen, 'first')).toBeVisible()
  await writeFile(join(folder, 'second.md'), 'x')
  await expect(row(screen, 'second')).toBeVisible()
  await rm(join(folder, 'first.md'))
  await expect(row(screen, 'first')).toHaveCount(0)
})

test('a renamed file shows under its new name', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'old.md': 'x' })
  await app.open('/')
  await expect(row(screen, 'old')).toBeVisible()
  await rename(join(folder, 'old.md'), join(folder, 'new.md'))
  await expect(row(screen, 'new')).toBeVisible()
  await expect(row(screen, 'old')).toHaveCount(0)
})

test('a change in a repo shows there and leaves the folders the person opened open', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { '.repos/site/src/main.rs': 'x' })
  await app.open('/')
  await row(screen, 'src').click()
  await expect(row(screen, 'main.rs')).toBeVisible()
  await writeFile(join(folder, '.repos/site/src/lib.rs'), 'x')
  await expect(row(screen, 'lib.rs')).toBeVisible()
  await expect(row(screen, 'src')).toHaveAttribute('aria-expanded', 'true')
})

test('a repo that appears is drawn as a root of its own', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expect(row(screen, 'api')).toHaveCount(0)
  await mkdir(join(folder, '.repos/api'))
  await writeFile(join(folder, '.repos/api/main.go'), 'x')
  await expect(row(screen, 'api')).toBeVisible()
  await expect(row(screen, 'main.go')).toBeVisible()
})

test('a change inside a folder the repo ignores is not drawn', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { '.repos/site/.gitignore': 'dist/\n', '.repos/site/a.rs': 'x' })
  await app.open('/')
  await expect(row(screen, 'a.rs')).toBeVisible()
  await mkdir(join(folder, '.repos/site/dist'))
  await writeFile(join(folder, '.repos/site/dist/bundle.js'), 'x')
  await writeFile(join(folder, '.repos/site/b.rs'), 'x')
  await expect(row(screen, 'b.rs')).toBeVisible()
  await expect(row(screen, 'dist')).toHaveCount(0)
})

test('a page opened after the project was changed elsewhere draws it as it is', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', { 'a.md': 'x' })
  await app.open('/')
  await expect(row(screen, 'a')).toBeVisible()
  await seedProject({ daemon, sandbox }, 'other', { 'b.md': 'x' })
  await expect(row(screen, 'b')).toBeVisible()
  await expect(row(screen, 'a')).toHaveCount(0)
})
