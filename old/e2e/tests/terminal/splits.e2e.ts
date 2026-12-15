import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'
import { type Fixtures, run, waitForFile } from '../../fixtures/helpers.ts'

const pane = (screen: Fixtures['screen'], number: number) => screen.getByRole('group', `Pane ${number}`)

const boxes = (browser: Fixtures['browser']) =>
  browser.evaluate(() =>
    [...document.querySelectorAll('[role="group"][aria-label^="Pane "]')].map((element) => {
      const { left, top, width, height } = element.getBoundingClientRect()
      return { left: Math.round(left), top: Math.round(top), width: Math.round(width), height: Math.round(height) }
    }),
  )

const sessionsOf = async (api: Fixtures['api']) =>
  ((await api.request('GET', '/api/terminals')) as { terminals: { session: string }[] }).terminals.map((one) => one.session).sort()

const focusedPane = (browser: Fixtures['browser']) =>
  browser.evaluate(() => document.activeElement?.closest('[role="group"]')?.getAttribute('aria-label') ?? null)

async function openTerminal(app: Fixtures['app'], screen: Fixtures['screen'], browser: Fixtures['browser']) {
  await app.open('/')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Terminal').click()
  await pane(screen, 1).click()
  await expect.poll(() => focusedPane(browser)).toBe('Pane 1')
}

async function split(browser: Fixtures['browser'], keys: string, opened: string) {
  await browser.keyboard.press(keys)
  await expect.poll(() => focusedPane(browser)).toBe(opened)
}

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
})

test('⌘D opens a shell to the right with the keyboard in it, and the first shell carries on', async ({ app, screen, browser, disk }) => {
  await openTerminal(app, screen, browser)
  await run(browser, 'export MARK=first-shell')

  await split(browser, 'Meta+d', 'Pane 2')
  const [first, second] = await boxes(browser)
  expect(second!.left).toBeGreaterThan(first!.left)
  expect(second!.top).toBe(first!.top)
  await run(browser, 'echo "second[$MARK]" > second.txt')
  expect(await waitForFile(disk, 'projects/p/second.txt')).toBe('second[]\n')

  await pane(screen, 1).click()
  await run(browser, 'echo "$MARK" > first.txt')
  expect(await waitForFile(disk, 'projects/p/first.txt')).toBe('first-shell\n')
  await expect(screen.getByRole('tab', 'Terminal')).toHaveCount(1)
})

test('⌘⇧D opens a shell below, and a reload brings nested panes back to the same shells and sizes', async ({ app, screen, browser, disk }) => {
  await openTerminal(app, screen, browser)
  await split(browser, 'Meta+d', 'Pane 2')
  await split(browser, 'Meta+Shift+d', 'Pane 3')
  await run(browser, 'export MARK=third-shell')
  const [, second, third] = await boxes(browser)
  expect(third!.top).toBeGreaterThan(second!.top)
  expect(third!.left).toBe(second!.left)

  await screen.getByRole('separator', 'Resize panes').first().press('ArrowRight')
  await expect.poll(async () => (await boxes(browser))[1]!.left).toBeGreaterThan(second!.left)
  const resized = await boxes(browser)

  await browser.reload()
  await expect(pane(screen, 3)).toBeVisible()
  await expect.poll(() => boxes(browser)).toEqual(resized)
  await pane(screen, 3).click()
  await run(browser, 'echo "$MARK" > third.txt')
  expect(await waitForFile(disk, 'projects/p/third.txt')).toBe('third-shell\n')
})

test('a pane goes when its shell exits or it is closed, and the last takes the tab', async ({ app, screen, browser, api }) => {
  await openTerminal(app, screen, browser)
  await split(browser, 'Meta+d', 'Pane 2')
  await split(browser, 'Meta+d', 'Pane 3')
  await expect.poll(() => sessionsOf(api)).toEqual(['terminal:1', 'terminal:2', 'terminal:3'])

  await pane(screen, 1).click()
  await run(browser, 'exit')
  await expect(pane(screen, 3)).toBeHidden()
  await expect.poll(() => sessionsOf(api)).toEqual(['terminal:2', 'terminal:3'])
  await expect.poll(() => focusedPane(browser)).toBe('Pane 1')

  await pane(screen, 2).hover()
  await screen.getByRole('button', 'Close pane 2').click()
  await expect.poll(() => sessionsOf(api)).toEqual(['terminal:2'])
  await expect(pane(screen, 2)).toBeHidden()

  await pane(screen, 1).click()
  await run(browser, 'exit')
  await expect(screen.getByRole('tab', 'Terminal')).toBeHidden()
})

test('closing a split tab ends every shell in it', async ({ app, screen, browser, api }) => {
  await openTerminal(app, screen, browser)
  await split(browser, 'Meta+d', 'Pane 2')
  await expect.poll(() => sessionsOf(api)).toEqual(['terminal:1', 'terminal:2'])

  await screen.getByRole('button', 'Close Terminal').click()

  await expect(screen.getByRole('tab', 'Terminal')).toBeHidden()
  await expect.poll(() => sessionsOf(api)).toEqual([])
})

test('⌘D in the bottom terminal leaves the tab above it whole', async ({ app, screen, browser }) => {
  await openTerminal(app, screen, browser)
  await browser.keyboard.press('Meta+j')
  await screen.getByRole('region', 'Terminal panel').click()
  await browser.keyboard.press('Meta+d')
  await run(browser, 'echo still-$((40+2))')
  await expect(screen.getByText('still-42')).toBeVisible()
  await expect(pane(screen, 2)).toBeHidden()
})
