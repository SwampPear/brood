import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { seedProfiles, seedProject } from '../fixtures/helpers.ts'

test('the extensions installed are listed with the files each one opens', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Profile Settings').click()
  await screen.getByRole('tab', 'Extensions').click()
  await expect(screen.getByRole('list', 'Extensions').getByRole('listitem', 'charts')).toContainText('.chart')
})
