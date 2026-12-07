import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Screen = Parameters<Parameters<typeof test>[1]>[0]['screen']

async function chooseFromProjectsMenu(screen: Screen, item: string) {
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', item).tap()
}

async function recentProjects(screen: Screen): Promise<string[]> {
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Recent').tap()
  const items = screen.getByRole('menuitemradio')
  await expect(items.first()).toBeVisible()
  const names = (await items.allTextContents()).map((name) => name.trim())
  await items.first().press('Escape')
  await expect(screen.getByRole('menu', 'Projects')).toBeHidden()
  return names
}

async function createThroughUi(screen: Screen, name: string) {
  await chooseFromProjectsMenu(screen, 'New project')
  await screen.getByLabel('Name').fill(name)
  await screen.getByRole('button', 'Create Project').tap()
}

test('creating a project makes its folder, opens it and lists it as recent', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await app.open('/')
  await createThroughUi(screen, 'handbook')
  await expect(screen.getByRole('dialog', 'New Project')).toBeHidden()
  await expect(screen.getByText('handbook')).toBeVisible()
  expect(await disk.exists('home/handbook')).toBe(true)
  expect(await recentProjects(screen)).toEqual(['handbook'])
})

test('creating a project refuses an empty, a taken and a dotted name', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/')
  await chooseFromProjectsMenu(screen, 'New project')
  const dialog = screen.getByRole('dialog', 'New Project')
  const create = dialog.getByRole('button', 'Create Project')

  await expect(create).toBeDisabled()
  await dialog.getByLabel('Name').fill('   ')
  await expect(create).toBeDisabled()

  await dialog.getByLabel('Name').fill('handbook')
  await create.tap()
  await expect(dialog.getByRole('alert')).toHaveText('handbook already exists.')
  await expect(dialog).toBeVisible()

  await dialog.getByLabel('Name').fill('.hidden')
  await create.tap()
  await expect(dialog.getByRole('alert')).toHaveText('A project name cannot start with a dot.')
  await expect(dialog).toBeVisible()
  expect(await disk.list('home')).toEqual(['handbook'])
})

test('the project picker says when there are none and marks the open one', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/')
  await chooseFromProjectsMenu(screen, 'Open project')
  const picker = screen.getByRole('dialog', 'Open Project')
  await expect(picker.getByText('There are no projects yet.')).toBeVisible()
  await picker.getByRole('button', 'Close').tap()

  await api.createProject('handbook')
  await api.createProject('research')
  await app.open('/')
  await chooseFromProjectsMenu(screen, 'Open project')
  await expect(picker.getByRole('button', 'research')).toHaveAttribute('aria-current', 'true')
  await expect(picker.getByRole('button', 'handbook')).toHaveAttribute('aria-current', 'false')

  await picker.getByRole('button', 'handbook').tap()
  await expect(picker).toBeHidden()
  await expect(screen.getByText('handbook')).toBeVisible()
})

test('recent projects list the most recent first and reorder on a switch', async ({ app, screen, api }) => {
  await api.createProfile()
  for (const name of ['handbook', 'research', 'personal']) await api.createProject(name)
  await app.open('/')
  expect(await recentProjects(screen)).toEqual(['personal', 'research', 'handbook'])

  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Recent').tap()
  await screen.getByRole('menuitemradio', 'handbook').tap()
  await expect(screen.getByText('handbook')).toBeVisible()
  expect(await recentProjects(screen)).toEqual(['handbook', 'personal', 'research'])
})

test('renaming a project from its settings moves its folder, and a taken name changes nothing', async ({ app, screen, api, disk, backend, browser }) => {
  await api.createProfile()
  await api.createProject('research')
  await api.createProject('handbook')
  await app.open('/')

  await chooseFromProjectsMenu(screen, 'Settings')
  const settings = screen.getByRole('tabpanel', 'Project')
  await expect(settings.getByLabel('Name')).toHaveValue('handbook')
  await expect(settings.getByText(join(backend.homeDir, 'handbook'))).toBeVisible()
  await settings.getByLabel('Name').fill('notes')
  await settings.getByRole('button', 'Rename').tap()
  await expect(settings.getByText(join(backend.homeDir, 'notes'))).toBeVisible()
  expect(await disk.list('home')).toEqual(['notes', 'research'])

  await settings.getByLabel('Name').fill('research')
  await settings.getByRole('button', 'Rename').tap()
  await expect(settings.getByRole('alert')).toHaveText('research already exists.')
  expect(await disk.list('home')).toEqual(['notes', 'research'])

  await browser.reload()
  await expect(settings.getByLabel('Name')).toHaveValue('notes')

  await screen.getByRole('link', 'Back').tap()
  await expect(screen.getByText('notes')).toBeVisible()
  expect(await recentProjects(screen)).toEqual(['notes', 'research'])
})

test('deleting a project from its settings opens the next recent one, and the last leaves no project', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.createProject('research')
  await api.createRepo('api')
  await app.open('/')

  await chooseFromProjectsMenu(screen, 'Settings')
  await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
  const confirm = screen.getByRole('dialog', 'Delete research?')
  await expect(confirm.getByText("research's folder is deleted from disk, with every repo in it.")).toBeVisible()
  await expect(confirm.getByText('This cannot be undone.')).toBeVisible()
  await confirm.getByRole('button', 'Delete Project').tap()
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('handbook')
  expect(await disk.exists('home/research')).toBe(false)
  expect(await disk.exists('home/research/api')).toBe(false)
  expect(await disk.list('home')).toEqual(['handbook'])

  await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
  await screen.getByRole('dialog', 'Delete handbook?').getByRole('button', 'Delete Project').tap()
  await expect(screen.getByRole('tab', 'Project')).toBeHidden()
  expect(await disk.list('home')).toEqual([])
  await screen.getByRole('link', 'Back').tap()
  await expect(screen.getByText('No project')).toBeVisible()
})
