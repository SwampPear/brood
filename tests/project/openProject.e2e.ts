import { expect } from 'e2e'
import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { row } from '../fixtures/helpers.ts'

async function chooseOpenProject(screen: Parameters<Parameters<typeof test>[1]>[0]['screen']) {
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await screen.getByRole('menuitem', 'Open Project').click()
}

test('Open Project opens the folder the dialog answers with', async ({ app, screen, sandbox }) => {
  const folder = join(sandbox.projectsDir, 'existing')
  await mkdir(join(folder, '.repos'), { recursive: true })
  await writeFile(join(folder, 'note.md'), 'x')
  await writeFile(sandbox.chosenFolder, folder)
  await app.open('/')
  await chooseOpenProject(screen)
  await expect(row(screen, 'note')).toBeVisible()
  await expect(screen.getByText('existing', { exact: true }).first()).toBeVisible()
})

test('a cancelled folder dialog opens nothing', async ({ app, screen }) => {
  await app.open('/')
  await chooseOpenProject(screen)
  await expect(screen.getByText('No project', { exact: true })).toBeVisible()
  await expect(screen.getByText('execution error')).toHaveCount(0)
  await expect(screen.getByText('is not a brood project')).toHaveCount(0)
})

test('a folder that is not a project is refused where the person can read it', async ({ app, screen, sandbox }) => {
  const folder = join(sandbox.projectsDir, 'plain')
  await mkdir(folder)
  await writeFile(sandbox.chosenFolder, folder)
  await app.open('/')
  await chooseOpenProject(screen)
  await expect(screen.getByText('is not a brood project', { exact: false }).first()).toBeVisible()
  await expect(screen.getByText('No project', { exact: true })).toBeVisible()
})
