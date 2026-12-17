import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { seedProfiles } from '../fixtures/helpers.ts'

test('the profile menu offers Select Profile and Settings', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await expect(screen.getByRole('menuitem', 'Select Profile')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Profile Settings')).toBeVisible()
})

test('Select Profile lists the other profiles and New Profile, not the current one', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Select Profile').click()
  await expect(screen.getByRole('menuitem', 'Work')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'New Profile')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Personal')).toHaveCount(0)
})

test('a profile in the submenu shows its initial', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Select Profile').click()
  await expect(screen.getByRole('menuitem', 'Work')).toContainText('W')
})

test('choosing an item closes the menu', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Profile Settings').click()
  await expect(screen.getByRole('menu')).toHaveCount(0)
})

test('Escape closes the menu', async ({ app, screen, daemon, sandbox }) => {
  await seedProfiles({ daemon, sandbox })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await expect(screen.getByRole('menu')).toBeVisible()
  await screen.getByRole('menu').press('Escape')
  await expect(screen.getByRole('menu')).toHaveCount(0)
})

test('choosing a profile opens it, and it is still open after a reload', async ({ app, screen, daemon, sandbox, disk }) => {
  await seedProfiles({ daemon, sandbox })
  await app.open('/')
  await screen.getByRole('button', 'Profiles').click()
  await screen.getByRole('menuitem', 'Select Profile').click()
  await screen.getByRole('menuitem', 'Work').click()
  await expect(screen.getByRole('group', 'Profile')).toContainText('Work')
  expect((await disk.readJson<{ profile: string }>('userData/config.json')).profile).toBe('Work')
  await app.open('/')
  await expect(screen.getByRole('group', 'Profile')).toContainText('Work')
})

test('a first profile is made from the menu, opens, and a taken name is refused', async ({ app, screen, disk }) => {
  const askFor = async (name: string) => {
    await screen.getByRole('button', 'Profiles').click()
    await screen.getByRole('menuitem', 'Select Profile').click()
    await screen.getByRole('menuitem', 'New Profile').click()
    const dialog = screen.getByRole('dialog', 'New Profile')
    await dialog.getByRole('textbox').fill(name)
    await dialog.getByRole('button', 'Create Profile').click()
    return dialog
  }
  await app.open('/')
  await expect(screen.getByRole('group', 'Profile')).toContainText('No profile')
  await expect(await askFor('Home')).toBeHidden()
  await expect(screen.getByRole('group', 'Profile')).toContainText('Home')
  const config = await disk.readJson<{ profile: string; profiles: { name: string }[] }>('userData/config.json')
  expect(config.profile).toBe('Home')
  expect(config.profiles.map((profile) => profile.name)).toEqual(['Home'])

  await expect((await askFor('Home')).getByText('Home already exists.')).toBeVisible()
})
