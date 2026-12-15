import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

test('the project row names the open project', async ({ app, screen }) => {
  await app.open('/')
  await expect(screen.getByText('handbook', { exact: true })).toBeVisible()
})

test('the project menu offers Select Project and Settings', async ({ app, screen }) => {
  await app.open('/')
  await screen.getByRole('button', 'Projects').click()
  await expect(screen.getByRole('menuitem', 'Select Project')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Settings')).toBeVisible()
})

test('Select Project lists every project with the open one checked, then Open Project and New Project', async ({ app, screen }) => {
  await app.open('/')
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await expect(screen.getByRole('menuitemradio', 'handbook')).toHaveAttribute('aria-checked', 'true')
  await expect(screen.getByRole('menuitemradio', 'notes')).toHaveAttribute('aria-checked', 'false')
  await expect(screen.getByRole('menuitem', 'Open Project')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'New Project')).toBeVisible()
})

test('choosing a project item closes the menu', async ({ app, screen }) => {
  await app.open('/')
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await screen.getByRole('menuitemradio', 'notes').click()
  await expect(screen.getByRole('menu')).toHaveCount(0)
})
