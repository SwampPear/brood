import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

test('a first run writes the settings and asks for a profile', async ({ app, screen, disk }) => {
  await app.open('/')
  await expect(screen.getByRole('dialog', 'Welcome to Brood')).toBeVisible()
  expect(await disk.read('userData/User/settings.json')).toBe('{}\n')
})

test('config.json is written at the first change, not on start', async ({ app, screen, disk }) => {
  await app.open('/')
  const welcome = screen.getByRole('dialog', 'Welcome to Brood')
  await expect(welcome).toBeVisible()
  expect(await disk.exists('userData/config.json')).toBe(false)

  await welcome.getByRole('textbox', 'Name').fill('ada')
  await welcome.getByRole('button', 'Create Profile').click()
  await expect(welcome).toBeHidden()
  expect(await disk.exists('userData/config.json')).toBe(true)
})

test('with no project open there are no project settings', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/')
  await screen.getByRole('button', 'Projects').tap()
  await expect(screen.getByRole('menuitem', 'Select Project')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Settings')).toBeHidden()
})

test('settings already on disk are kept byte for byte', async ({ app, screen, sandbox, backend, api, disk }) => {
  const settings = '{\n  // mine\n  "editor.fontSize": 14,\n}'
  await writeFile(join(sandbox.userDataDir, 'User', 'settings.json'), settings)
  await backend.restart()
  await api.createProfile()
  await app.open('/')
  await expect(screen.getByText('No project')).toBeVisible()
  expect(await disk.read('userData/User/settings.json')).toBe(settings)
})

test('a config that will not parse is set aside and the app starts from the defaults', async ({ app, screen, sandbox, backend, api, disk }) => {
  const garbage = '{"project": "handbook",'
  await writeFile(join(sandbox.userDataDir, 'config.json'), garbage)
  await backend.restart()
  await api.createProfile()
  await app.open('/')
  await expect(screen.getByText('No project')).toBeVisible()
  expect(await disk.read('userData/config.json.malformed')).toBe(garbage)
  expect(backend.stderr()).toContain('would not parse')
})

test('the open project survives a restart', async ({ app, screen, api, backend, browser }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/')
  await expect(screen.getByText('handbook')).toBeVisible()
  await backend.restart()
  await browser.reload()
  await expect(screen.getByText('handbook')).toBeVisible()
  await expect(screen.getByText('No project')).toBeHidden()
})
