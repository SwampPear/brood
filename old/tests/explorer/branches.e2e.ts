import { expect } from 'e2e'
import { writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { test } from '../fixtures/brood.ts'
import { type Screen, git, openNewTab, row, run, seedProject, seedRepository, waitForFile } from '../fixtures/helpers.ts'

async function askForBranch(screen: Screen, name: string, from = 'main') {
  await screen.getByRole('button', `Branch ${from}`).click()
  await screen.getByRole('menuitem', 'New Branch').click()
  const dialog = screen.getByRole('dialog', 'New Branch')
  await dialog.getByRole('textbox').fill(name)
  await dialog.getByRole('button', 'Create Branch').click()
  return dialog
}

async function deleteWorktree(screen: Screen, name: string) {
  await screen.getByRole('button', `Options for ${name}`).click()
  await screen.getByRole('menuitem', 'Delete Worktree').click()
}

test('a new branch gets a worktree of its own, cut from the default branch, and is chosen', async ({ app, screen, daemon, sandbox }) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  await app.open('/')
  await expect(await askForBranch(screen, 'feature/login')).toBeHidden()
  await expect(screen.getByRole('button', 'Branch feature/login')).toBeVisible()
  await expect(row(screen, 'feature/login')).toHaveAttribute('aria-expanded', 'true')
  expect(git(join(worktrees, 'feature-login'), 'branch', '--show-current')).toBe('feature/login')
  expect(git(repo, 'branch', '--show-current')).toBe('main')

  git(join(worktrees, 'feature-login'), 'commit', '--quiet', '--allow-empty', '--message=ahead')
  await expect(await askForBranch(screen, 'next', 'feature/login')).toBeHidden()
  await expect(screen.getByRole('button', 'Branch next')).toBeVisible()
  expect(git(join(worktrees, 'next'), 'rev-parse', 'HEAD')).toBe(git(repo, 'rev-parse', 'main'))
})

test('a name that is taken or that git does not take is refused in the dialog, and nothing is made', async ({ app, screen, daemon, sandbox, disk }) => {
  const { repo } = await seedRepository({ daemon, sandbox })
  await app.open('/')
  const dialog = await askForBranch(screen, 'main')
  await expect(dialog.getByRole('alert')).toHaveText('The branch main already exists.')
  await dialog.getByRole('textbox').fill('bad..name')
  await expect(dialog.getByRole('alert')).toHaveCount(0)
  await dialog.getByRole('button', 'Create Branch').click()
  await expect(dialog.getByRole('alert')).toHaveText('"bad..name" is not a name git takes for a branch.')
  await dialog.getByRole('button', 'Close').click()
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  expect(git(repo, 'branch', '--format=%(refname:short)')).toBe('main')
  expect(await disk.exists('projects/handbook/.brood/worktrees/api')).toBe(false)
})

test('the menu lists the checkouts and then the branches with none, and choosing one goes to it', async ({ app, screen, daemon, sandbox, disk }) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  git(repo, 'worktree', 'add', '-b', 'zeta', join(worktrees, 'zeta'))
  await app.open('/')
  await row(screen, 'main.go').click()
  git(repo, 'branch', 'bare')

  await screen.getByRole('button', 'Branch main').click()
  await expect(screen.getByRole('menuitemradio', 'bare')).toBeVisible()
  const offered = await Promise.all((await screen.getByRole('menuitemradio').all()).map((one) => one.textContent()))
  expect(offered).toEqual(['main', 'zeta', 'bare'])
  await expect(screen.getByRole('menuitemradio', 'main')).toHaveAttribute('aria-checked', 'true')

  await screen.getByRole('menuitemradio', 'bare').click()
  await expect(row(screen, 'bare')).toHaveAttribute('aria-expanded', 'true')
  expect(await disk.exists('projects/handbook/.brood/worktrees/api/bare/.git')).toBe(true)
  await expect(screen.getByRole('tab', 'main.go')).toHaveCount(0)

  await screen.getByRole('button', 'Branch bare').click()
  await screen.getByRole('menuitemradio', 'main').click()
  await expect(screen.getByRole('tab', 'main.go')).toHaveAttribute('aria-selected', 'true')
})

test('deleting a worktree keeps its branch and takes its tabs and shells with it', async ({ app, screen, browser, daemon, sandbox, disk }) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  git(repo, 'worktree', 'add', '-b', 'feature', join(worktrees, 'feature'))
  await app.open('/')
  await row(screen, 'feature').click()
  await openNewTab(screen, 'Terminal')
  await screen.getByRole('tabpanel', 'Terminal').click()
  await run(browser, 'echo up > ../up.txt')
  await waitForFile(disk, 'projects/handbook/.brood/worktrees/api/up.txt')

  await deleteWorktree(screen, 'feature')
  await expect(row(screen, 'feature')).toHaveCount(0)
  await expect(screen.getByRole('tab')).toHaveCount(0)
  await expect(screen.getByRole('button', 'Branch main')).toBeVisible()
  expect(await (await fetch(`${daemon.apiUrl}/api/terminals`)).json()).toEqual([])
  expect(await disk.exists('projects/handbook/.brood/worktrees/api/feature')).toBe(false)
  expect(git(repo, 'branch', '--list', 'feature')).toContain('feature')
})

test('a worktree with changes is not deleted and says why, and the repo’s own checkout and one made outside are not offered it', async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  const { repo, worktrees } = await seedRepository({ daemon, sandbox })
  git(repo, 'worktree', 'add', '-b', 'feature', join(worktrees, 'feature'))
  git(repo, 'worktree', 'add', '-b', 'elsewhere', join(sandbox.root, 'elsewhere'))
  await writeFile(join(worktrees, 'feature/draft.go'), 'x')
  await app.open('/')
  await expect(row(screen, 'elsewhere')).toBeVisible()
  await expect(screen.getByRole('button', /^Options for/)).toHaveCount(1)
  await deleteWorktree(screen, 'feature')
  await expect(screen.getByRole('alert').first()).toContainText('contains modified or untracked files')
  await expect(row(screen, 'feature')).toBeVisible()
  expect(await disk.exists('projects/handbook/.brood/worktrees/api/feature/draft.go')).toBe(true)
})

test('a project with no repository has no branch menu', async ({ app, screen, daemon, sandbox }) => {
  await seedProject({ daemon, sandbox }, 'handbook', { '.repos/site/main.rs': 'x' })
  await app.open('/')
  await expect(row(screen, 'main.rs')).toBeVisible()
  await expect(screen.getByRole('button', /^Branch/)).toHaveCount(0)
})
