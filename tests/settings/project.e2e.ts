import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { row, seedProject, type Screen } from '../fixtures/helpers.ts'

async function openProjectSettings(screen: Screen) {
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Project Settings').click()
}

test('Project Settings opens a tab with the project’s name and folder', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await openProjectSettings(screen)
  await expect(screen.getByRole('tab', 'Project Settings')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('textbox', 'Name')).toHaveValue('handbook')
  await expect(screen.getByText(folder, { exact: true })).toBeVisible()
  await expect(screen.getByRole('button', 'Rename')).toBeDisabled()
})

test('a rename moves the folder, keeps the project open and keeps its tabs', async ({ app, screen, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await row(screen, 'one').click()
  await openProjectSettings(screen)
  await screen.getByRole('textbox', 'Name').fill('manual')
  await screen.getByRole('button', 'Rename').click()
  await expect(screen.getByRole('textbox', 'Name')).toHaveValue('manual')
  await expect(screen.getByRole('button', 'Rename')).toBeDisabled()
  expect(await disk.list('projects')).toEqual(['manual'])
  await expect(screen.getByRole('tab', 'Project Settings')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'one')).toBeVisible()
  await expect(row(screen, 'one')).toBeVisible()
  await app.open('/')
  await expect(screen.getByRole('textbox', 'Name')).toHaveValue('manual')
})

test('a name already taken says so and moves nothing', async ({ app, screen, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'diary')
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openProjectSettings(screen)
  await screen.getByRole('textbox', 'Name').fill('diary')
  await screen.getByRole('button', 'Rename').click()
  await expect(screen.getByText('diary already exists.').first()).toBeVisible()
  expect(await disk.list('projects')).toEqual(['diary', 'handbook'])
})

test('delete waits for the name to be typed, then takes the folder and opens the other project', async ({ app, screen, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'diary', { 'd.md': 'x' })
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openProjectSettings(screen)
  await screen.getByRole('tab', 'Danger Zone').click()
  await screen.getByRole('button', 'Delete Project…').click()
  const dialog = screen.getByRole('dialog')
  await expect(dialog.getByRole('button', 'Delete Project')).toBeDisabled()
  await dialog.getByRole('textbox', 'Type handbook to confirm').fill('handbook')
  await dialog.getByRole('button', 'Delete Project').click()
  await expect(screen.getByRole('dialog')).toHaveCount(0)
  expect(await disk.list('projects')).toEqual(['diary'])
  await expect(row(screen, 'd')).toBeVisible()
  await expect(screen.getByRole('tab', 'Project Settings')).toHaveCount(0)
})

test('deleting the only project leaves none open', async ({ app, screen, daemon, sandbox, disk }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openProjectSettings(screen)
  await screen.getByRole('tab', 'Danger Zone').click()
  await screen.getByRole('button', 'Delete Project…').click()
  await screen.getByRole('textbox', 'Type handbook to confirm').fill('handbook')
  await screen.getByRole('dialog').getByRole('button', 'Delete Project').click()
  await expect(screen.getByText('No project', { exact: true })).toBeVisible()
  expect(await disk.list('projects')).toEqual([])
})

test('the project settings list their sections down the side, with deletion in one of its own', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await openProjectSettings(screen)
  const sidebar = screen.getByRole('navigation', 'Project Settings')
  await expect(sidebar.getByRole('tab')).toHaveText(['General', 'Danger Zone'])
  await expect(sidebar.getByRole('tab', 'General')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('button', 'Delete Project…')).toBeHidden()

  await sidebar.getByRole('tab', 'Danger Zone').click()
  await expect(screen.getByRole('button', 'Delete Project…')).toBeVisible()
  await expect(screen.getByRole('textbox', 'Name')).toBeHidden()
})
