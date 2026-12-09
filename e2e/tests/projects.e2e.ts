import { chmod, mkdir, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

type Screen = Parameters<Parameters<typeof test>[1]>[0]['screen']

async function chooseFromProjectsMenu(screen: Screen, item: string) {
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', item).tap()
}

async function openSelectProject(screen: Screen) {
  await chooseFromProjectsMenu(screen, 'Select Project')
  await expect(screen.getByRole('menuitem', 'New Project')).toBeVisible()
}

async function listedProjects(screen: Screen): Promise<string[]> {
  await openSelectProject(screen)
  const names = (await screen.getByRole('menuitemradio').allTextContents()).map((name) => name.trim())
  await screen.getByRole('menuitem', 'New Project').press('Escape')
  await expect(screen.getByRole('menu', 'Projects')).toBeHidden()
  return names
}

async function openNewProject(screen: Screen) {
  await openSelectProject(screen)
  await screen.getByRole('menuitem', 'New Project').tap()
}

test('creating a project makes its folder in the profile’s, opens it and lists it', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await app.open('/')
  await openNewProject(screen)
  await screen.getByLabel('Name').fill('handbook')
  await screen.getByRole('button', 'Create Project').tap()
  await expect(screen.getByRole('dialog', 'New Project')).toBeHidden()
  await expect(screen.getByText('handbook')).toBeVisible()
  expect(await disk.exists('home/you/handbook/.repos')).toBe(true)
  expect(await disk.exists('home/you/handbook/.brood')).toBe(true)
  expect(await listedProjects(screen)).toEqual(['handbook'])
})

test('creating a project refuses an empty name, a taken and a dotted name', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/')
  await openNewProject(screen)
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
  expect(await disk.list('home/you')).toEqual(['handbook', 'profile.json'])
})

test('the profile’s projects are the folders in its own that hold .repos, read from disk', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await mkdir(join(sandbox.profileDir('you'), 'vault', '.repos', 'notes'), { recursive: true })
  await mkdir(join(sandbox.profileDir('you'), 'loose'), { recursive: true })
  await writeFile(join(sandbox.profileDir('you'), 'loose', 'mine.md'), 'mine')
  await app.open('/')
  expect(await listedProjects(screen)).toEqual(['handbook', 'vault'])

  await openSelectProject(screen)
  await screen.getByRole('menuitemradio', 'vault').tap()
  await expect(screen.getByRole('treeitem', 'notes')).toBeVisible()
  expect(await disk.exists('home/you/vault/.brood')).toBe(true)
  expect(await disk.list('home/you/loose')).toEqual(['mine.md'])
  expect(await disk.exists('userData/config.json')).toBe(true)
  expect(await disk.read('userData/config.json')).not.toContain('handbook')
})

test('a project whose folder went away still lets the app load and can be deleted from its settings', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.createProject('vault')
  await rm(join(sandbox.profileDir('you'), 'vault'), { recursive: true })

  await app.open('/')
  await expect(screen.getByText('There is no project named vault.')).toBeVisible()
  await chooseFromProjectsMenu(screen, 'Settings')
  await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
  await screen.getByRole('dialog', 'Delete vault?').getByLabel('Type vault to confirm').fill('vault')
  await screen.getByRole('dialog', 'Delete vault?').getByRole('button', 'Delete Project').tap()
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('handbook')
  expect(await disk.list('home/you')).toEqual(['handbook', 'profile.json'])
})

test('a project whose folder cannot be read stays open when deletion fails', async ({ api, backend, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await chmod(sandbox.profileDir('you'), 0)
  let response: Response
  try {
    response = await fetch(`${backend.apiUrl}/api/projects?name=handbook`, {
      method: 'DELETE',
    })
  } finally {
    await chmod(sandbox.profileDir('you'), 0o755)
  }

  expect(response.status).toBe(500)
  expect(await api.request<{ project: string }>('GET', '/api/config')).toMatchObject({ project: 'handbook' })
  expect(await disk.exists('home/you/handbook')).toBe(true)
})

test('each profile lists and opens its own projects, and switching profile switches project', async ({ app, screen, api, browser, disk }) => {
  await api.createProfile('work')
  await api.createProject('handbook')
  await api.createProfile('you')
  await api.createProject('diary')
  await app.open('/')
  expect(await listedProjects(screen)).toEqual(['diary'])

  await screen.getByRole('button', 'Profiles').tap()
  await screen.getByRole('menuitem', 'Select Profile').tap()
  await screen.getByRole('menuitem', 'work').tap()
  await expect(screen.getByRole('group', 'Profile').getByText('work')).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['handbook'])
  await browser.reload()
  expect(await listedProjects(screen)).toEqual(['handbook'])
  expect((await api.request<{ project: string }>('GET', '/api/config')).project).toBe('handbook')
  expect(await disk.exists('home/work/handbook/.repos')).toBe(true)
  expect(await disk.exists('home/you/diary/.repos')).toBe(true)
})

test('Select Project lists the projects by name, marks the open one, and opens the one picked', async ({ app, screen, api }) => {
  await api.createProfile()
  for (const name of ['research', 'handbook', 'personal']) await api.createProject(name)
  await app.open('/')
  await openSelectProject(screen)
  await expect(screen.getByRole('menuitemradio', 'personal')).toHaveAttribute('aria-checked', 'true')
  expect((await screen.getByRole('menuitemradio').allTextContents()).map((name) => name.trim())).toEqual(['handbook', 'personal', 'research'])

  await screen.getByRole('menuitemradio', 'handbook').tap()
  await expect(screen.getByText('handbook')).toBeVisible()
  expect((await api.request<{ project: string }>('GET', '/api/config')).project).toBe('handbook')
})

test('renaming a project from its settings renames its folder, and a taken name changes nothing', async ({
  app,
  screen,
  api,
  disk,
  sandbox,
  browser,
}) => {
  await api.createProfile()
  await api.createProject('research')
  await api.createProject('handbook')
  await app.open('/')

  await chooseFromProjectsMenu(screen, 'Settings')
  const settings = screen.getByRole('tabpanel', 'Project')
  await expect(settings.getByLabel('Name')).toHaveValue('handbook')
  await expect(settings.getByText(join(sandbox.profileDir('you'), 'handbook'))).toBeVisible()
  await settings.getByLabel('Name').fill('notes')
  await settings.getByRole('button', 'Rename').tap()
  await expect(settings.getByRole('button', 'Rename')).toBeDisabled()
  await expect(settings.getByText(join(sandbox.profileDir('you'), 'notes'))).toBeVisible()
  expect(await disk.list('home/you')).toEqual(['notes', 'profile.json', 'research'])

  await settings.getByLabel('Name').fill('research')
  await settings.getByRole('button', 'Rename').tap()
  await expect(settings.getByRole('alert')).toHaveText('research already exists.')
  expect(await disk.list('home/you')).toEqual(['notes', 'profile.json', 'research'])

  await browser.reload()
  await expect(settings.getByLabel('Name')).toHaveValue('notes')

  await screen.getByRole('link', 'Back').tap()
  await expect(screen.getByText('notes')).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['notes', 'research'])
})

test('deleting a project from its settings opens the next one, and the last leaves no project', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.createProject('research')
  await api.createRepo('api')
  await app.open('/')

  await chooseFromProjectsMenu(screen, 'Settings')
  await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
  const confirm = screen.getByRole('dialog', 'Delete research?')
  await expect(confirm.getByRole('button', 'Delete Project')).toBeDisabled()
  await confirm.getByLabel('Type research to confirm').fill('researc')
  await expect(confirm.getByRole('button', 'Delete Project')).toBeDisabled()
  await confirm.getByLabel('Type research to confirm').fill('research')
  await confirm.getByRole('button', 'Delete Project').tap()
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('handbook')
  expect(await disk.exists('home/you/research')).toBe(false)
  expect(await disk.list('home/you')).toEqual(['handbook', 'profile.json'])

  await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
  await screen.getByRole('dialog', 'Delete handbook?').getByLabel('Type handbook to confirm').fill('handbook')
  await screen.getByRole('dialog', 'Delete handbook?').getByRole('button', 'Delete Project').tap()
  await expect(screen.getByRole('tab', 'Project')).toBeHidden()
  expect(await disk.list('home/you')).toEqual(['profile.json'])
  await screen.getByRole('link', 'Back').tap()
  await expect(screen.getByText('No project')).toBeVisible()
})
