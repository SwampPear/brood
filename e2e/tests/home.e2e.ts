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

test('the empty main pane draws the logo in the color scheme', async ({ app, browser }) => {
  await app.open('/')
  const logo = await browser.evaluate(() => {
    const tile = document.querySelector('main [role="img"]')!
    const mark = tile.firstElementChild!
    return { tile: getComputedStyle(tile).backgroundColor, mark: getComputedStyle(mark).backgroundColor, maskImage: getComputedStyle(mark).maskImage }
  })
  const scheme = await browser.evaluate(() => {
    const root = getComputedStyle(document.documentElement)
    return { ink: root.getPropertyValue('--color-ink').trim(), raised: root.getPropertyValue('--color-sand-50').trim() }
  })
  expect(logo.tile).toBe(hexToRgb(scheme.ink))
  expect(logo.mark).toBe(hexToRgb(scheme.raised))
  expect(logo.maskImage).toContain('/logo-mark-dark.svg')
})

function hexToRgb(hex: string) {
  const [red, green, blue] = [1, 3, 5].map((start) => parseInt(hex.slice(start, start + 2), 16))
  return `rgb(${red}, ${green}, ${blue})`
}
