import { expect } from 'e2e'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { git, rightClick, row, seedProject, seedRepository } from '../fixtures/helpers.ts'

const files = {
  'notes.md': '# notes',
  'plan/ideas.md': 'x',
  '.repos/site/README.md': 'x',
}

test('a file is deleted from its right click, its name typed, and its tab goes with it', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await row(screen, 'notes').click()
  await expect(screen.getByRole('tab', 'notes')).toBeVisible()
  await rightClick(browser, 'treeitem', 'notes')
  await screen.getByRole('menuitem', 'Delete', { exact: true }).click()
  const confirm = screen.getByRole('dialog', 'Delete notes?')
  await expect(confirm.getByRole('button', 'Delete File')).toBeDisabled()
  await confirm.getByLabel('Type notes to confirm').fill('notes')
  await confirm.getByRole('button', 'Delete File').click()
  await expect(confirm).toBeHidden()
  await expect(screen.getByRole('tab', 'notes')).toHaveCount(0)
  expect(await disk.exists('projects/handbook/notes.md')).toBe(false)
  await expect(row(screen, 'notes')).toHaveCount(0)
})

test('a folder is deleted with everything in it, and the tabs of its files close', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await row(screen, 'plan').click()
  await row(screen, 'ideas').click()
  await expect(screen.getByRole('tab', 'ideas')).toBeVisible()
  await rightClick(browser, 'treeitem', 'plan')
  await screen.getByRole('menuitem', 'Delete', { exact: true }).click()
  const confirm = screen.getByRole('dialog', 'Delete plan?')
  await confirm.getByLabel('Type plan to confirm').fill('plan')
  await confirm.getByRole('button', 'Delete Folder').click()
  await expect(confirm).toBeHidden()
  await expect(screen.getByRole('tab', 'ideas')).toHaveCount(0)
  expect(await disk.exists('projects/handbook/plan')).toBe(false)
  await expect(row(screen, 'plan')).toHaveCount(0)
})

test("a root's row and the empty tree offer no delete", async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await rightClick(browser, 'treeitem', 'site')
  await expect(screen.getByRole('menuitem', 'New', { exact: true })).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Delete', { exact: true })).toHaveCount(0)
  await browser.keyboard.press('Escape')
  await rightClick(browser, 'tree', 'Files')
  await expect(screen.getByRole('menuitem', 'New', { exact: true })).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Delete', { exact: true })).toHaveCount(0)
})

test('a worktree is deleted from its right click', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  git(repo, 'worktree', 'add', '-b', 'feature', join(worktrees, 'feature'))
  await app.open('/')
  await expect(row(screen, 'feature')).toBeVisible()
  await rightClick(browser, 'treeitem', 'feature')
  await expect(screen.getByRole('menuitem', 'Delete', { exact: true })).toHaveCount(0)
  await screen.getByRole('menuitem', 'Delete Worktree').click()
  await expect(row(screen, 'feature')).toHaveCount(0)
  expect(await disk.exists('projects/handbook/.brood/worktrees/api/feature')).toBe(false)
})

test('cancelling leaves the file', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await rightClick(browser, 'treeitem', 'notes')
  await screen.getByRole('menuitem', 'Delete', { exact: true }).click()
  const confirm = screen.getByRole('dialog', 'Delete notes?')
  await confirm.getByRole('button', 'Cancel').click()
  await expect(confirm).toBeHidden()
  expect(await disk.exists('projects/handbook/notes.md')).toBe(true)
  await expect(row(screen, 'notes')).toBeVisible()
})
