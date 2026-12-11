import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

test('first run asks for a profile, and later runs open the last one', async ({ app, screen, browser, api, backend, disk }) => {
  await app.open('/')
  const welcome = screen.getByRole('dialog', 'Welcome to Brood')
  await expect(welcome).toBeVisible()
  await expect(welcome.getByRole('button', 'Close')).toBeHidden()
  await welcome.getByRole('textbox', 'Name').fill('ada')
  await welcome.getByRole('button', 'Create Profile').click()
  await expect(welcome).toBeHidden()
  await expect(screen.getByText('ada')).toBeVisible()

  await api.createProfile('grace', '#22d3ee')
  await api.request('POST', '/api/profiles/open', { name: 'ada' })
  await backend.restart()
  await browser.reload()
  await expect(screen.getByText('ada')).toBeVisible()
  await expect(screen.getByRole('dialog')).toBeHidden()
  expect((await disk.readJson<{ profile: string }>('userData/config.json')).profile).toBe('ada')
})

test('when the backend cannot be reached, a line says so and nothing else loads', async ({ app, screen, browser, backend }) => {
  await browser.route(`${backend.apiUrl}/**`, (route) => route.abort())
  await app.open('/')
  await expect(screen.getByText(/^Brood could not start:/)).toBeVisible()
  await expect(screen.getByRole('dialog')).toBeHidden()
  await expect(screen.getByRole('tree')).toBeHidden()
})
