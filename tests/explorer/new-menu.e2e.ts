import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { type Fixtures, rightClick, seedProject } from '../fixtures/helpers.ts'

// Opens New from a right click and checks what it offers, by whole labels.
async function expectNewOffers({ screen, browser }: Pick<Fixtures, 'screen' | 'browser'>, role: string, name: string, labels: string[]) {
  await rightClick(browser, role, name)
  await screen.getByRole('menuitem', 'New', { exact: true }).click()
  for (const label of labels) await expect(screen.getByRole('menuitem', label, { exact: true })).toBeVisible()
  await expect(screen.getByRole('menuitem', /^New ./)).toHaveCount(0)
}

test("the sidebar's New offers a Repo, without saying New again", async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expectNewOffers({ screen, browser }, 'tree', 'Files', ['Repo'])
  await screen.getByRole('menuitem', 'Repo', { exact: true }).click()
  await expect(screen.getByRole('dialog', 'New Repo')).toBeVisible()
})

test("a root's New offers a File, a Folder and From Extension, without saying New again", async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expectNewOffers({ screen, browser }, 'treeitem', 'handbook', ['File', 'Folder', 'From Extension'])
  await screen.getByRole('menuitem', 'From Extension', { exact: true }).click()
  await screen.getByRole('menuitem', 'Chart').click()
  await expect(screen.getByRole('tab', 'Untitled.chart')).toHaveAttribute('aria-selected', 'true')
})

test("the agents' New offers an Agent and a Folder, without saying New again", async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expectNewOffers({ screen, browser }, 'tree', 'Agents', ['Agent', 'Folder'])
  await screen.getByRole('menuitem', 'Agent', { exact: true }).click()
  await expect(screen.getByRole('region', 'Agent Untitled')).toBeVisible()
})

test("the automations' New offers an Automation and a Folder, without saying New again", async ({ app, screen, browser, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook')
  await app.open('/')
  await expectNewOffers({ screen, browser }, 'tree', 'Automations', ['Automation', 'Folder'])
  await screen.getByRole('menuitem', 'Automation', { exact: true }).click()
  await expect(screen.getByRole('region', 'Automation Untitled')).toBeVisible()
})
