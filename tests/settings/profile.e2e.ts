import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { seedProfiles, seedProject } from '../fixtures/helpers.ts'

async function openSettings(screen: Parameters<typeof seedProfiles>[0] extends never ? never : any) {
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Settings').click()
}

test('Settings in the profile menu opens a settings tab on the profile', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await openSettings(screen)
  await expect(screen.getByRole('tab', 'Settings')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('textbox', 'Name')).toHaveValue('Personal')
  await expect(screen.getByRole('radio', '#818cf8')).toHaveAttribute('aria-checked', 'true')
})

test('Save is off until something changes, and a rename is saved on the profile and shown in the menu', async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await openSettings(screen)
  await expect(screen.getByRole('button', 'Save')).toBeDisabled()
  await screen.getByRole('textbox', 'Name').fill('Home')
  await screen.getByRole('button', 'Save').click()
  await expect(screen.getByRole('group', 'Profile')).toContainText('Home')
  await expect(screen.getByRole('button', 'Save')).toBeDisabled()
  const saved = await disk.readJson<{
    profile: string
    profiles: { name: string }[]
  }>('userData/config.json')
  expect(saved.profile).toBe('Home')
  expect(saved.profiles.map((one) => one.name)).toEqual(['Home', 'Work'])
})

test('a colour picked is saved on the profile and outlives a reload', async ({ app, screen, daemon, sandbox, disk }) => {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await openSettings(screen)
  await screen.getByRole('radio', '#22d3ee').click()
  await screen.getByRole('button', 'Save').click()
  await expect(screen.getByRole('button', 'Save')).toBeDisabled()
  expect((await disk.readJson<{ profiles: { color: string }[] }>('userData/config.json')).profiles[0].color).toBe('#22d3ee')
  await app.open('/')
  await expect(screen.getByRole('tab', 'Settings')).toBeVisible()
  await expect(screen.getByRole('radio', '#22d3ee')).toHaveAttribute('aria-checked', 'true')
})

test('a name already taken says so and changes nothing', async ({ app, screen, daemon, sandbox, disk }) => {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await openSettings(screen)
  await screen.getByRole('textbox', 'Name').fill('Work')
  await screen.getByRole('button', 'Save').click()
  await expect(screen.getByRole('alert')).toContainText('Work already exists.')
  const saved = await disk.readJson<{
    profile: string
    profiles: { name: string }[]
  }>('userData/config.json')
  expect(saved.profile).toBe('Personal')
  expect(saved.profiles.map((one) => one.name)).toEqual(['Personal', 'Work'])
})

test('Settings from the menu shows the tab already open rather than a second', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'one.md': 'x' })
  await app.open('/')
  await openSettings(screen)
  await openSettings(screen)
  await expect(screen.getByRole('tab', 'Settings')).toHaveCount(1)
})
