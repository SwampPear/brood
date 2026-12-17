import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { seedProfiles, seedProject } from '../fixtures/helpers.ts'

test('the home page shows the project, the profile and the main area', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expect(screen.getByText('handbook', { exact: true }).first()).toBeVisible()
  await expect(screen.getByRole('group', 'Profile')).toContainText('Personal')
  await expect(screen.getByRole('img', 'brood')).toBeVisible()
})

test('the page is titled brood', async ({ app, browser }) => {
  await app.open('/')
  await expect(browser).toHaveTitle('brood')
})
