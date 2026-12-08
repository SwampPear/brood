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
})

test('the empty main pane draws the logo in the color scheme, and follows a theme change', async ({ app, api, browser }) => {
  const logo = () =>
    browser.evaluate(() => {
      const tile = document.querySelector('main [role="img"]')!
      const mark = tile.firstElementChild!
      return { tile: getComputedStyle(tile).backgroundColor, mark: getComputedStyle(mark).backgroundColor, maskImage: getComputedStyle(mark).maskImage }
    })
  await app.open('/')
  const sand = await logo()
  expect(sand.tile).toBe('rgb(43, 36, 25)')
  expect(sand.mark).toBe('rgb(254, 252, 248)')
  expect(sand.maskImage).toContain('/logo-mark-dark.svg')

  await api.request('PUT', '/api/profiles', { from: 'tester', name: 'tester', color: '#c084fc', theme: 'ink' })
  await browser.reload()
  await expect.poll(async () => (await logo()).tile).toBe('rgb(236, 228, 211)')
  expect((await logo()).mark).toBe('rgb(22, 21, 20)')
})
