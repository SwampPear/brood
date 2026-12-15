import { expect } from 'e2e'
import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { row } from '../fixtures/helpers.ts'

async function openDialog(screen: Parameters<Parameters<typeof test>[1]>[0]['screen']) {
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await screen.getByRole('menuitem', 'New Project').click()
  await expect(screen.getByRole('dialog', 'New Project')).toBeVisible()
}

test('New Project asks for a name and a location and makes the project there', async ({ app, screen, sandbox, disk }) => {
  await app.open('/')
  await openDialog(screen)
  await expect(screen.getByRole('button', 'Create Project')).toBeDisabled()
  await screen.getByRole('textbox', 'Name').fill('handbook')
  await screen.getByRole('textbox', 'Location').fill(sandbox.projectsDir)
  await screen.getByRole('button', 'Create Project').click()
  await expect(screen.getByRole('dialog')).toHaveCount(0)
  await expect(row(screen, 'handbook')).toBeVisible()
  expect(await disk.exists('projects/handbook/.repos')).toBe(true)
})

test('Choose… fills the location from the folder dialog', async ({ app, screen, sandbox }) => {
  await writeFile(sandbox.chosenFolder, sandbox.projectsDir)
  await app.open('/')
  await openDialog(screen)
  await screen.getByRole('button', 'Choose…').click()
  await expect(screen.getByRole('textbox', 'Location')).toHaveValue(sandbox.projectsDir)
})

test('a cancelled folder dialog leaves the location as it was', async ({ app, screen }) => {
  await app.open('/')
  await openDialog(screen)
  await screen.getByRole('textbox', 'Location').fill('/somewhere')
  await screen.getByRole('button', 'Choose…').click()
  await expect(screen.getByRole('textbox', 'Location')).toHaveValue('/somewhere')
  await expect(screen.getByRole('alert')).toHaveCount(0)
})

test('a project that already exists is refused in the dialog, which stays open', async ({ app, screen, sandbox }) => {
  await mkdir(join(sandbox.projectsDir, 'handbook'))
  await app.open('/')
  await openDialog(screen)
  await screen.getByRole('textbox', 'Name').fill('handbook')
  await screen.getByRole('textbox', 'Location').fill(sandbox.projectsDir)
  await screen.getByRole('button', 'Create Project').click()
  await expect(screen.getByRole('alert')).toContainText('already exists')
  await expect(screen.getByRole('dialog', 'New Project')).toBeVisible()
})

test('typing again takes back the refusal', async ({ app, screen, sandbox }) => {
  await mkdir(join(sandbox.projectsDir, 'handbook'))
  await app.open('/')
  await openDialog(screen)
  await screen.getByRole('textbox', 'Name').fill('handbook')
  await screen.getByRole('textbox', 'Location').fill(sandbox.projectsDir)
  await screen.getByRole('button', 'Create Project').click()
  await expect(screen.getByRole('alert')).toBeVisible()
  await screen.getByRole('textbox', 'Name').fill('handbook2')
  await expect(screen.getByRole('alert')).toHaveCount(0)
})

test('a name that cannot be a folder is refused', async ({ app, screen, sandbox }) => {
  await app.open('/')
  await openDialog(screen)
  await screen.getByRole('textbox', 'Name').fill('a/b')
  await screen.getByRole('textbox', 'Location').fill(sandbox.projectsDir)
  await screen.getByRole('button', 'Create Project').click()
  await expect(screen.getByRole('alert')).toContainText('slash')
})

test('a location that is not there is refused', async ({ app, screen, sandbox }) => {
  await app.open('/')
  await openDialog(screen)
  await screen.getByRole('textbox', 'Name').fill('handbook')
  await screen.getByRole('textbox', 'Location').fill(join(sandbox.projectsDir, 'nowhere'))
  await screen.getByRole('button', 'Create Project').click()
  await expect(screen.getByRole('alert')).toContainText('no folder')
})

test('Close and Escape dismiss the dialog without making anything', async ({ app, screen, disk }) => {
  await app.open('/')
  await openDialog(screen)
  await screen.getByRole('button', 'Close').click()
  await expect(screen.getByRole('dialog')).toHaveCount(0)
  await openDialog(screen)
  await screen.getByRole('textbox', 'Name').press('Escape')
  await expect(screen.getByRole('dialog')).toHaveCount(0)
  expect(await disk.list('projects')).toEqual([])
})
