import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { rightClick, row, seedProject, seedRepository } from '../fixtures/helpers.ts'

const files = {
  'notes.md': '# notes',
  'plan/ideas.md': 'x',
  '.repos/site/README.md': 'x',
}

test('a right click on the tree makes a file at the top of the notes, and opens it', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await rightClick(browser, 'tree', 'Files')
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  await screen.getByRole('menuitem', 'File', { exact: true }).click()
  const dialog = screen.getByRole('dialog', 'New File')
  await dialog.getByRole('textbox', 'Name').fill('todo.md')
  await dialog.getByRole('button', 'Create File').click()
  await expect(dialog).toBeHidden()
  await expect(screen.getByRole('tab', 'todo')).toHaveAttribute('aria-selected', 'true')
  await expect(row(screen, 'todo')).toBeVisible()
  expect(await disk.read('projects/handbook/todo.md')).toBe('')
})

test('a right click on a folder makes a folder in it, and opens the folder to show it', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await rightClick(browser, 'treeitem', 'plan')
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  await screen.getByRole('menuitem', 'Folder', { exact: true }).click()
  const dialog = screen.getByRole('dialog', 'New Folder')
  await dialog.getByRole('textbox', 'Name').fill('drafts')
  await dialog.getByRole('button', 'Create Folder').click()
  await expect(dialog).toBeHidden()
  await expect(row(screen, 'plan')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'drafts')).toBeVisible()
  expect(await disk.list('projects/handbook/plan')).toContain('drafts')
})

test("a right click on a file makes a file beside it, in that file's root", async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await rightClick(browser, 'treeitem', 'README')
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  await screen.getByRole('menuitem', 'File', { exact: true }).click()
  const dialog = screen.getByRole('dialog', 'New File')
  await dialog.getByRole('textbox', 'Name').fill('main.rs')
  await dialog.getByRole('button', 'Create File').click()
  await expect(dialog).toBeHidden()
  expect(await disk.exists('projects/handbook/.repos/site/main.rs')).toBe(true)
})

test('a name taken is refused with why, and the dialog stays open', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await rightClick(browser, 'tree', 'Files')
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  await screen.getByRole('menuitem', 'Folder', { exact: true }).click()
  const dialog = screen.getByRole('dialog', 'New Folder')
  await dialog.getByRole('textbox', 'Name').fill('plan')
  await dialog.getByRole('button', 'Create Folder').click()
  await expect(dialog.getByRole('alert')).toContainText('plan is taken')
})

test('a new repo can be a plain folder, with a README in it', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await rightClick(browser, 'tree', 'Files')
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  await screen.getByRole('menuitem', 'Repo', { exact: true }).click()
  const dialog = screen.getByRole('dialog', 'New Repo')
  await dialog.getByRole('textbox', 'Name').fill('docs')
  await dialog.getByRole('button', 'Git').click()
  await screen.getByRole('menuitemradio', 'Plain folder').click()
  await dialog.getByRole('button', 'Create Repo').click()
  await expect(dialog).toBeHidden()
  await expect(row(screen, 'docs')).toBeVisible()
  expect(await disk.read('projects/handbook/.repos/docs/README.md')).toBe('# docs\n')
  expect(await disk.exists('projects/handbook/.repos/docs/.git')).toBe(false)
})

test('a new repo can be cloned from a remote, and one that cannot be is refused and leaves nothing', async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { repo } = await seedRepository({ daemon, sandbox })
  await app.open('/')
  await expect(row(screen, 'api')).toBeVisible()
  await rightClick(browser, 'tree', 'Files')
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  await screen.getByRole('menuitem', 'Repo', { exact: true }).click()
  const dialog = screen.getByRole('dialog', 'New Repo')
  await dialog.getByRole('button', 'Git').click()
  await screen.getByRole('menuitemradio', 'Clone a remote').click()
  await dialog.getByRole('textbox', 'Name').fill('copy')
  await dialog.getByRole('textbox', 'Remote URL').fill(`${repo}-missing`)
  await dialog.getByRole('button', 'Create Repo').click()
  await expect(dialog.getByRole('alert')).toContainText('git refused')
  expect(await disk.exists('projects/handbook/.repos/copy')).toBe(false)

  await dialog.getByRole('textbox', 'Remote URL').fill(repo)
  await dialog.getByRole('button', 'Create Repo').click()
  await expect(dialog).toBeHidden()
  await expect(row(screen, 'copy')).toBeVisible()
  expect(await disk.read('projects/handbook/.repos/copy/main.go')).toBe('x')
})

test('a file made at the top of a closed root opens the root to show it', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await row(screen, 'handbook').click()
  await expect(row(screen, 'notes')).toHaveCount(0)
  await rightClick(browser, 'treeitem', 'handbook')
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  await screen.getByRole('menuitem', 'File', { exact: true }).click()
  const dialog = screen.getByRole('dialog', 'New File')
  await dialog.getByRole('textbox', 'Name').fill('todo.md')
  await dialog.getByRole('button', 'Create File').click()
  await expect(row(screen, 'handbook')).toHaveAttribute('aria-expanded', 'true')
  await expect(row(screen, 'todo')).toBeVisible()
})

test("a right click's New offers each extension's file type, and makes one with its extension added", async ({ app, screen, browser, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await rightClick(browser, 'treeitem', 'plan')
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  await screen.getByRole('menuitem', 'From Extension', { exact: true }).click()
  await screen.getByRole('menuitem', 'Chart').click()
  const dialog = screen.getByRole('dialog', 'New Chart')
  await dialog.getByRole('textbox', 'Name').fill('roadmap')
  await dialog.getByRole('button', 'Create Chart').click()
  await expect(dialog).toBeHidden()
  await expect(screen.getByRole('tab', 'roadmap.chart')).toHaveAttribute('aria-selected', 'true')
  expect(await disk.read('projects/handbook/plan/roadmap.chart')).toBe('')
})

test("a right click on a repository's row offers New Repo itself, with no New submenu around it", async ({ app, screen, browser, daemon, sandbox }) => {
  await seedRepository({ daemon, sandbox })
  await app.open('/')
  await expect(row(screen, 'api')).toBeVisible()
  await rightClick(browser, 'treeitem', 'api')
  await expect(screen.getByRole('menuitem', 'New', { exact: true })).toHaveCount(0)
  await screen.getByRole('menuitem', 'New Repo').click()
  await expect(screen.getByRole('dialog', 'New Repo')).toBeVisible()
})
