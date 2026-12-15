import { expect } from 'e2e'
import { rename, rm } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { dragTab, middleClick, rightClick, row, seedProject } from '../fixtures/helpers.ts'

const files = {
  'one.md': 'x',
  'two.md': 'x',
  'three.md': 'x',
  '.repos/site/main.rs': 'x',
}

const tab = (screen: Parameters<typeof row>[0], name: string) => screen.getByRole('tab', name)

async function openFiles(screen: Parameters<typeof row>[0], ...names: string[]) {
  for (const name of names) await row(screen, name).click()
}

test('with nothing open the strip is empty and the main area shows', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await expect(screen.getByRole('tab')).toHaveCount(0)
  await expect(screen.getByRole('img', 'brood')).toBeVisible()
})

test('clicking a file opens a tab for it and shows it', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one')
  await expect(tab(screen, 'one')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tabpanel', 'one')).toBeVisible()
  await expect(screen.getByRole('img', 'brood')).toBeHidden()
})

test('a file clicked again shows its tab and opens no second', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two', 'one')
  await expect(screen.getByRole('tab')).toHaveCount(2)
  await expect(tab(screen, 'one')).toHaveAttribute('aria-selected', 'true')
})

test('picking a tab shows it, and Enter on a focused tab does the same', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two')
  await tab(screen, 'one').click()
  await expect(screen.getByRole('tabpanel', 'one')).toBeVisible()
  await expect(row(screen, 'one')).toHaveAttribute('aria-selected', 'true')
  await tab(screen, 'two').focus()
  await tab(screen, 'two').press('Enter')
  await expect(tab(screen, 'two')).toHaveAttribute('aria-selected', 'true')
})

test('a file of a repo opens a tab as well', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'main.rs')
  await expect(tab(screen, 'main.rs')).toHaveAttribute('aria-selected', 'true')
})

test('closing the tab on show shows the one after it, or the one before it at the end', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two', 'three')
  await tab(screen, 'one').click()
  await screen.getByRole('button', 'Close one').click()
  await expect(tab(screen, 'two')).toHaveAttribute('aria-selected', 'true')
  await tab(screen, 'three').click()
  await screen.getByRole('button', 'Close three').click()
  await expect(tab(screen, 'two')).toHaveAttribute('aria-selected', 'true')
})

test('closing a tab not on show leaves the one on show', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two')
  await screen.getByRole('button', 'Close one').click()
  await expect(screen.getByRole('tab')).toHaveCount(1)
  await expect(tab(screen, 'two')).toHaveAttribute('aria-selected', 'true')
})

test('closing the last tab shows the main area again, and the file is no longer selected', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one')
  await screen.getByRole('button', 'Close one').click()
  await expect(screen.getByRole('img', 'brood')).toBeVisible()
  await expect(row(screen, 'one')).toHaveAttribute('aria-selected', 'false')
})

test('the strip, and the tab on show, come back after a reload', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two')
  await tab(screen, 'one').click()
  await app.open('/')
  await expect(screen.getByRole('tab')).toHaveCount(2)
  await expect(tab(screen, 'one')).toHaveAttribute('aria-selected', 'true')
})

test('a file deleted on disk closes its tab', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two')
  await rm(join(folder, 'two.md'))
  await expect(tab(screen, 'two')).toHaveCount(0)
  await expect(tab(screen, 'one')).toHaveAttribute('aria-selected', 'true')
})

test('a file renamed on disk closes its tab', async ({ app, screen, daemon, sandbox }) => {
  const folder = await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one')
  await rename(join(folder, 'one.md'), join(folder, 'uno.md'))
  await expect(row(screen, 'uno')).toBeVisible()
  await expect(screen.getByRole('tab')).toHaveCount(0)
})

test('each project keeps its own tabs', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'other', { 'other-note.md': 'x' })
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one')
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await screen.getByRole('menuitemradio', 'other').click()
  await expect(row(screen, 'other-note')).toBeVisible()
  await expect(screen.getByRole('tab')).toHaveCount(0)
  await openFiles(screen, 'other-note')
  await screen.getByRole('button', 'Projects').click()
  await screen.getByRole('menuitem', 'Select Project').click()
  await screen.getByRole('menuitemradio', 'handbook').click()
  await expect(tab(screen, 'one')).toBeVisible()
  await expect(tab(screen, 'other-note')).toHaveCount(0)
})

const menuItem = (screen: Parameters<typeof row>[0], name: string) => screen.getByRole('menuitem', name)

test('close others, from a tab’s menu, closes every tab but that one', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two', 'three')
  await rightClick(browser, 'tab', 'two')
  await menuItem(screen, 'Close Others').click()
  await expect(screen.getByRole('tab')).toHaveCount(1)
  await expect(tab(screen, 'two')).toHaveAttribute('aria-selected', 'true')
})

test('close to the right keeps the tabs before it', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two', 'three')
  await rightClick(browser, 'tab', 'one')
  await menuItem(screen, 'Close to the Right').click()
  await expect(screen.getByRole('tab')).toHaveCount(1)
  await expect(tab(screen, 'one')).toBeVisible()
})

test('close to the right and close others are left out where there is nothing to close', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one')
  await rightClick(browser, 'tab', 'one')
  await expect(menuItem(screen, 'Close')).toBeVisible()
  await expect(menuItem(screen, 'Close All')).toBeVisible()
  await expect(menuItem(screen, 'Close to the Right')).toHaveCount(0)
  await expect(menuItem(screen, 'Close Others')).toHaveCount(0)
})

test('the last tab’s menu leaves out close to the right but keeps close others', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two')
  await rightClick(browser, 'tab', 'two')
  await expect(menuItem(screen, 'Close to the Right')).toHaveCount(0)
  await expect(menuItem(screen, 'Close Others')).toBeVisible()
})

test('close all empties the strip and shows the main area again', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two')
  await rightClick(browser, 'tab', 'one')
  await menuItem(screen, 'Close All').click()
  await expect(screen.getByRole('tab')).toHaveCount(0)
  await expect(screen.getByRole('img', 'brood')).toBeVisible()
})

test('a middle click closes a tab', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two')
  await middleClick(browser, 'tab', 'one')
  await expect(screen.getByRole('tab')).toHaveCount(1)
  await expect(tab(screen, 'one')).toHaveCount(0)
})

const order = async (screen: Parameters<typeof row>[0], names: string[]) => {
  const placed = await Promise.all(names.map(async (name) => ({ name, x: (await tab(screen, name).boundingBox())!.x })))
  return placed.sort((a, b) => a.x - b.x).map(({ name }) => name)
}

test('a tab dragged past another takes its place, stays there after a reload, and leaves the tab on show', async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
}) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two', 'three')
  await dragTab(browser, tab(screen, 'one'), tab(screen, 'three'), 'after')
  await expect.poll(() => order(screen, ['one', 'two', 'three'])).toEqual(['two', 'three', 'one'])
  await expect(tab(screen, 'three')).toHaveAttribute('aria-selected', 'true')
  await dragTab(browser, tab(screen, 'one'), tab(screen, 'two'), 'before')
  await expect.poll(() => order(screen, ['one', 'two', 'three'])).toEqual(['one', 'two', 'three'])
  await dragTab(browser, tab(screen, 'three'), tab(screen, 'one'), 'before')
  await expect.poll(() => order(screen, ['one', 'two', 'three'])).toEqual(['three', 'one', 'two'])
  await browser.reload()
  await expect(tab(screen, 'three')).toHaveAttribute('aria-selected', 'true')
  expect(await order(screen, ['one', 'two', 'three'])).toEqual(['three', 'one', 'two'])
})

test('a tab dropped past the last one goes to the end', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', files)
  await app.open('/')
  await openFiles(screen, 'one', 'two')
  await dragTab(browser, tab(screen, 'one'), tab(screen, 'two'), 'past')
  await expect.poll(() => order(screen, ['one', 'two'])).toEqual(['two', 'one'])
})

test('with no tab open the New tab button lines up with the pane under it', async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  const button = (await screen.getByRole('button', 'New tab').boundingBox())!
  const pane = await browser.evaluate(() => document.querySelector('[role="img"][aria-label="brood"]')!.parentElement!.getBoundingClientRect().x)
  expect(button.x).toBe(pane)
})
