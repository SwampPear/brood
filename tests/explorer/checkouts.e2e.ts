import { expect } from 'e2e'
import { rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { git, openNewTab, row, run, seedRepository, waitForFile } from '../fixtures/helpers.ts'

test('a repository holds a row for each checkout, and a worktree made in a terminal appears with no reload', async ({ app, screen, daemon, sandbox }) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  await app.open('/')
  await expect(row(screen, 'api')).toHaveAttribute('aria-level', '1')
  await expect(row(screen, 'main')).toHaveAttribute('aria-level', '2')
  await expect(row(screen, 'main.go')).toHaveAttribute('aria-level', '3')

  git(repo, 'worktree', 'add', '-b', 'feature/login', join(worktrees, 'feature-login'))
  await expect(row(screen, 'feature/login')).toHaveAttribute('aria-level', '2')
  await expect(row(screen, 'feature/login')).toHaveAttribute('aria-expanded', 'false')

  git(join(worktrees, 'feature-login'), 'switch', '-c', 'renamed')
  await expect(row(screen, 'renamed')).toBeVisible()
  await expect(row(screen, 'feature/login')).toHaveCount(0)
  git(repo, 'worktree', 'remove', join(worktrees, 'feature-login'))
  await expect(row(screen, 'renamed')).toHaveCount(0)
})

test('choosing a checkout opens it and brings back its tabs, beside the project’s own', async ({ app, screen, browser, daemon, sandbox }) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  git(repo, 'worktree', 'add', '-b', 'feature', join(worktrees, 'feature'))
  await writeFile(join(worktrees, 'feature/draft.go'), 'x')
  await app.open('/')
  await row(screen, 'notes').click()
  await row(screen, 'main.go').click()

  await row(screen, 'feature').click()
  await row(screen, 'draft.go').click()
  await expect(row(screen, 'main.go')).toHaveCount(1)
  await expect(screen.getByRole('tab', 'draft.go')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'notes')).toBeVisible()
  await expect(screen.getByRole('tab', 'main.go')).toHaveCount(0)

  await row(screen, 'main').click()
  await expect(screen.getByRole('tab', 'main.go')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'draft.go')).toHaveCount(0)
  await expect(row(screen, 'draft.go')).toHaveCount(0)
  await browser.reload()
  await expect(screen.getByRole('tab', 'main.go')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'draft.go')).toHaveCount(0)
})

test('a terminal and the bottom terminal open in the checkout on show, and each checkout has a bottom one of its own', async ({
  app,
  screen,
  browser,
  daemon,
  sandbox,
  disk,
}) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  git(repo, 'worktree', 'add', '-b', 'feature', join(worktrees, 'feature'))
  const panel = screen.getByRole('region', 'Terminal panel')
  const inFeature = 'projects/handbook/.brood/worktrees/api/feature'
  await app.open('/')
  await row(screen, 'feature').click()
  await expect(row(screen, 'feature')).toHaveAttribute('aria-expanded', 'true')
  await openNewTab(screen, 'Terminal')
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'echo here > tab.txt')
  expect(await waitForFile(disk, `${inFeature}/tab.txt`)).toBe('here\n')

  await browser.keyboard.press('Meta+j')
  await panel.click()
  await run(browser, 'echo here > panel.txt')
  expect(await waitForFile(disk, `${inFeature}/panel.txt`)).toBe('here\n')

  await row(screen, 'main').click()
  await expect(panel).toHaveCount(0)
  await expect(screen.getByRole('tab', 'Terminal')).toHaveCount(0)
  await row(screen, 'feature').click()
  await expect(panel).toBeVisible()
})

test('a checkout on show that goes hands over to its repo’s own', async ({ app, screen, daemon, sandbox }) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  git(repo, 'worktree', 'add', '-b', 'feature', join(worktrees, 'feature'))
  await writeFile(join(worktrees, 'feature/draft.go'), 'x')
  await app.open('/')
  await row(screen, 'main.go').click()
  await row(screen, 'feature').click()
  await row(screen, 'draft.go').click()
  await expect(screen.getByRole('tab', 'draft.go')).toBeVisible()
  await rm(join(worktrees, 'feature'), { recursive: true })
  await expect(screen.getByRole('tab', 'draft.go')).toHaveCount(0)
  await expect(screen.getByRole('tab', 'main.go')).toHaveAttribute('aria-selected', 'true')
})
