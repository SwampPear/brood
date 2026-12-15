import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { row, seedProject } from '../fixtures/helpers.ts'

const files = {
  'notes.md': '# notes',
  'plan/ideas.md': 'x',
  '.repos/site/src/main.rs': 'fn main() {}',
  '.repos/site/README.md': 'x',
  '.repos/site/.gitignore': 'dist/\n',
  '.repos/site/dist/bundle.js': 'x',
}

test('with no project open the tree is empty', async ({ app, screen }) => {
  await app.open('/')
  await expect(screen.getByRole('tree', 'Files')).toBeVisible()
  await expect(screen.getByRole('treeitem')).toHaveCount(0)
})

test('each root is drawn by its label, open, with its files under it', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await expect(row(screen, 'handbook')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'plan')).toHaveAttribute('aria-expanded', 'false')
  await expect(row(screen, 'notes')).toBeVisible()
  await expect(row(screen, 'site')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'src')).toBeVisible()
  await expect(row(screen, 'README')).toBeVisible()
})

test('a notes file is titled without .md and any other file carries its extension as a tag', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await row(screen, 'src').click()
  await expect(screen.getByRole('treeitem', { name: /^main\.rs/ })).toContainText('rs')
  await expect(row(screen, 'notes')).not.toContainText('md')
})

test('the project root leaves out the repos and the context folder, and a repo leaves out what its .gitignore names', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await expect(row(screen, '.repos')).toHaveCount(0)
  await expect(row(screen, 'dist')).toHaveCount(0)
  await expect(row(screen, '.gitignore')).toBeVisible()
})

test('clicking a folder opens and closes it', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await expect(row(screen, 'ideas')).toHaveCount(0)
  await row(screen, 'plan').click()
  await expect(row(screen, 'plan')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'ideas')).toBeVisible()
  await row(screen, 'plan').click()
  await expect(row(screen, 'ideas')).toHaveCount(0)
})

test('clicking a root closes it and its files', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await row(screen, 'site').click()
  await expect(row(screen, 'README')).toHaveCount(0)
  await expect(row(screen, 'notes')).toBeVisible()
})

test('clicking a file selects it', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await row(screen, 'notes').click()
  await expect(row(screen, 'notes')).toHaveAttribute('aria-selected', 'true')
  await row(screen, 'README').click()
  await expect(row(screen, 'notes')).toHaveAttribute('aria-selected', 'false')
})

test('choosing another project draws its files', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'other', { 'other-note.md': 'x' })
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await expect(row(screen, 'notes')).toBeVisible()
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await screen.getByRole('menuitemradio', 'other').click()
  await expect(row(screen, 'other-note')).toBeVisible()
  await expect(row(screen, 'notes')).toHaveCount(0)
})

test('a project folder that has gone is not drawn as an empty tree', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', files)
  await import('node:fs/promises').then(({ rm }) => rm(folder, { recursive: true }))
  await app.open('/')
  await expect(screen.getByRole('treeitem')).toHaveCount(0)
})
