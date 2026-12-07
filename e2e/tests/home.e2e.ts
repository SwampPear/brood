import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
})

test('the empty main pane shows the logo, and a tab covers it', async ({ app, screen }) => {
  await app.open('/')
  const logo = screen.getByRole('img', 'brood')
  await expect(logo).toBeVisible()

  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await expect(logo).toBeHidden()
})

test('the page icon is the logo', async ({ app, browser }) => {
  await app.open('/')
  const iconHref = await browser.evaluate(() => document.querySelector<HTMLLinkElement>('link[rel="icon"]')?.getAttribute('href'))
  expect(iconHref).toBe('/icon.png')
  const logoSrc = await browser.evaluate(() => document.querySelector('main img')?.getAttribute('src'))
  expect(logoSrc).toBe(iconHref)
})
