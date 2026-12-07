import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Fixtures = Parameters<Parameters<typeof test>[1]>[0]

async function run(browser: Fixtures['browser'], line: string) {
  await browser.keyboard.type(line)
  await browser.keyboard.press('Enter')
}

async function waitForFile(disk: Fixtures['disk'], path: string) {
  const deadline = Date.now() + 10_000
  while (!(await disk.exists(path))) {
    if (Date.now() > deadline) throw new Error(`${path} never appeared`)
    await new Promise((resolve) => setTimeout(resolve, 100))
  }
  return disk.read(path)
}

test.beforeEach(async ({ api }) => {
  await api.createProfile('tester')
  await api.createProject('p')
})

test('a new terminal tab runs a shell in the project folder', async ({ app, screen, browser, disk }) => {
  await app.open('/')
  await screen.getByRole('button', 'New terminal').click()

  await expect(screen.getByRole('tab', 'Terminal')).toHaveAttribute('aria-selected', 'true')
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'echo made-in-the-terminal > made.txt')

  expect(await waitForFile(disk, 'home/p/made.txt')).toBe('made-in-the-terminal\n')
})

test('a reload brings the tab back attached to the same shell', async ({ app, screen, browser }) => {
  await app.open('/')
  await screen.getByRole('button', 'New terminal').click()
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'export MARK=still-the-same-shell')

  await browser.reload()
  await screen.getByRole('tab', 'Terminal').click()
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'echo "[$MARK]"')

  await expect(screen.getByText('[still-the-same-shell]')).toBeVisible()
  await expect(screen.getByText(/shell this was attached to is gone/)).toBeHidden()
})

test('closing a tab ends its shell', async ({ app, screen, api }) => {
  await app.open('/')
  await screen.getByRole('button', 'New terminal').click()
  await expect(screen.getByRole('tabpanel', 'Terminal')).toBeVisible()

  await screen.getByRole('button', 'Close Terminal').click()

  await expect(screen.getByRole('tab', 'Terminal')).toBeHidden()
  await expect(screen.getByRole('tabpanel', 'Terminal')).toBeHidden()
  expect(await api.request('DELETE', '/api/terminal?session=terminal%3A1')).toEqual({ closed: false })
})

test('⌘J shows and hides the bottom terminal, which keeps its shell while hidden', async ({ app, screen, browser, disk }) => {
  await app.open('/')
  const panel = screen.getByRole('region', 'Terminal panel')
  await expect(panel).toBeHidden()

  await browser.keyboard.press('Meta+j')
  await expect(panel).toBeVisible()
  await expect(panel.getByRole('button', 'Shell')).toHaveAttribute('aria-pressed', 'true')
  await panel.click()
  await run(browser, 'export MARK=kept-while-hidden')

  await browser.keyboard.press('Meta+j')
  await expect(panel).toBeHidden()

  await browser.keyboard.press('Meta+j')
  await expect(panel).toBeVisible()
  await panel.click()
  await run(browser, 'echo "$MARK" > panel.txt')
  expect(await waitForFile(disk, 'home/p/panel.txt')).toBe('kept-while-hidden\n')

  await panel.getByRole('button', 'Hide terminal').click()
  await expect(panel).toBeHidden()
})

test('the bottom terminal goes away when its shell exits', async ({ app, screen, browser }) => {
  await app.open('/')
  await browser.keyboard.press('Meta+j')
  const panel = screen.getByRole('region', 'Terminal panel')
  await panel.click()
  await run(browser, 'exit')
  await expect(panel).toBeHidden()
})
