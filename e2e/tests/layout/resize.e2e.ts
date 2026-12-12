import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import { type Fixtures } from '../../fixtures/helpers.ts'

type Handle = ReturnType<Fixtures['screen']['getByRole']>

async function drag(browser: Fixtures['browser'], handle: Handle, by: { x?: number; y?: number }) {
  const box = (await handle.boundingBox())!
  const from = { x: box.x + box.width / 2, y: box.y + box.height / 2 }
  await browser.mouse.move(from.x, from.y)
  await browser.mouse.down()
  await browser.mouse.move(from.x + (by.x ?? 0) / 2, from.y + (by.y ?? 0) / 2)
  await browser.mouse.move(from.x + (by.x ?? 0), from.y + (by.y ?? 0))
  await browser.mouse.up()
}

const widthOf = async (element: Handle) => (await element.boundingBox())!.width
const heightOf = async (element: Handle) => (await element.boundingBox())!.height

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
})

test('the sidebar is dragged wider and narrower between its limits, keeps its width over a reload, and a double-click resets it', async ({
  app,
  screen,
  browser,
}) => {
  await app.open('/')
  const sidebar = screen.getByRole('complementary')
  const handle = screen.getByRole('separator', 'Resize sidebar')
  await expect.poll(() => widthOf(sidebar)).toBe(240)

  await drag(browser, handle, { x: 100 })
  await expect.poll(() => widthOf(sidebar)).toBe(340)
  await expect(handle).toHaveAttribute('aria-valuenow', '340')

  await drag(browser, handle, { x: 600 })
  await expect.poll(() => widthOf(sidebar)).toBe(480)

  await drag(browser, handle, { x: -600 })
  await expect.poll(() => widthOf(sidebar)).toBe(180)

  await browser.reload()
  await expect.poll(() => widthOf(sidebar)).toBe(180)

  await handle.dblclick()
  await expect.poll(() => widthOf(sidebar)).toBe(240)
})

test('the sidebar handle moves with the arrow keys and jumps to its limits with Home and End', async ({ app, screen, browser }) => {
  await app.open('/')
  const sidebar = screen.getByRole('complementary')
  const handle = screen.getByRole('separator', 'Resize sidebar')
  await expect.poll(() => widthOf(sidebar)).toBe(240)
  await handle.click()

  await browser.keyboard.press('ArrowRight')
  await expect.poll(() => widthOf(sidebar)).toBe(256)
  await browser.keyboard.press('Shift+ArrowLeft')
  await expect.poll(() => widthOf(sidebar)).toBe(192)
  await browser.keyboard.press('End')
  await expect.poll(() => widthOf(sidebar)).toBe(480)
  await browser.keyboard.press('Home')
  await expect.poll(() => widthOf(sidebar)).toBe(180)
})

test('a narrower window takes width from the sidebar before the main content, and gives it back when it widens', async ({ app, screen, browser }) => {
  await app.open('/')
  const sidebar = screen.getByRole('complementary')
  const handle = screen.getByRole('separator', 'Resize sidebar')
  await handle.click()
  await browser.keyboard.press('End')
  await expect.poll(() => widthOf(sidebar)).toBe(480)

  await browser.setViewport({ width: 900, height: 720 })
  await expect.poll(() => widthOf(sidebar)).toBe(412)

  await browser.setViewport({ width: 1280, height: 720 })
  await expect.poll(() => widthOf(sidebar)).toBe(480)
})

test('the terminal panel is dragged taller up to what the editor keeps above it, down to its minimum, and a double-click resets it', async ({
  app,
  screen,
  browser,
}) => {
  await app.open('/')
  await browser.keyboard.press('Meta+j')
  const panel = screen.getByRole('region', 'Terminal panel')
  const handle = screen.getByRole('separator', 'Resize terminal panel')
  await expect.poll(() => heightOf(panel)).toBe(260)

  await drag(browser, handle, { y: -100 })
  await expect.poll(() => heightOf(panel)).toBe(360)

  await drag(browser, handle, { y: -700 })
  await expect.poll(() => heightOf(panel)).toBe(512)
  expect((await panel.boundingBox())!.y).toBeGreaterThanOrEqual(200)

  await drag(browser, handle, { y: 700 })
  await expect.poll(() => heightOf(panel)).toBe(120)

  await app.open('/')
  await browser.keyboard.press('Meta+j')
  await expect.poll(() => heightOf(panel)).toBe(120)

  await handle.dblclick()
  await expect.poll(() => heightOf(panel)).toBe(260)
})
