import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { seedProject } from '../fixtures/helpers.ts'

test('with no project opened the row says so and the menu offers no Settings', async ({ app, screen }) => {
  await app.open('/')
  await expect(screen.getByText('No project', { exact: true })).toBeVisible()
  await screen.getByRole('button', 'Projects').click()
  await expect(screen.getByRole('menuitem', 'Select Project')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Project Settings')).toHaveCount(0)
})

test('the project row names the open project', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expect(screen.getByText('handbook', { exact: true }).first()).toBeVisible()
})

test('the project menu offers Select Project and Project Settings', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await screen.getByRole('button', 'Projects').click()
  await expect(screen.getByRole('menuitem', 'Select Project')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Project Settings')).toBeVisible()
})

test('Select Project lists every project with the open one checked, then Open Project and New Project', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'notes')
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await expect(screen.getByRole('menuitemradio', 'handbook')).toHaveAttribute('aria-checked', 'true')
  await expect(screen.getByRole('menuitemradio', 'notes')).toHaveAttribute('aria-checked', 'false')
  await expect(screen.getByRole('menuitem', 'Open Project')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'New Project')).toBeVisible()
})

test('choosing a project opens it, closes the menu and is kept by the daemon', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'notes')
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await screen.getByRole('menuitemradio', 'notes').click()
  await expect(screen.getByRole('menu')).toHaveCount(0)
  await expect(screen.getByText('notes', { exact: true }).first()).toBeVisible()
  expect((await (await fetch(`${daemon.apiUrl}/api/projects`)).json()).open).toBe(`${sandbox.projectsDir}/notes`)
})
