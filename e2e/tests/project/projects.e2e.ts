import { chmod, mkdir, rename, rm, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

type Screen = Parameters<Parameters<typeof test>[1]>[0]['screen']

async function chooseFromProjectsMenu(screen: Screen, item: string) {
  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', item).tap()
}

async function fromSelectProject(screen: Screen, item: string) {
  await chooseFromProjectsMenu(screen, 'Select Project')
  await screen.getByRole('menuitem', item).tap()
}

async function listedProjects(screen: Screen): Promise<string[]> {
  await chooseFromProjectsMenu(screen, 'Select Project')
  await expect(screen.getByRole('menuitem', 'New Project')).toBeVisible()
  const names = (await screen.getByRole('menuitemradio').allTextContents()).map((name) => name.trim())
  await screen.getByRole('menuitem', 'New Project').press('Escape')
  await expect(screen.getByRole('menu', 'Projects')).toBeHidden()
  return names
}

async function createThroughUi(screen: Screen, name: string, location: string) {
  await fromSelectProject(screen, 'New Project')
  await screen.getByLabel('Name').fill(name)
  await screen.getByLabel('Location').fill(location)
  await screen.getByRole('button', 'Create Project').tap()
}

test('creating a project makes its folder with its .repos, opens it and lists it', async ({ app, screen, api, disk, sandbox }) => {
  await api.createProfile()
  await app.open('/')
  await createThroughUi(screen, 'handbook', sandbox.projectsDir)
  await expect(screen.getByRole('dialog', 'New Project')).toBeHidden()
  await expect(screen.getByText('handbook')).toBeVisible()
  expect(await disk.exists('projects/handbook/.repos')).toBe(true)
  expect(await disk.exists('projects/handbook/.brood')).toBe(true)
  expect(await listedProjects(screen)).toEqual(['handbook'])
})

test('creating a project refuses an empty name or location, a taken and a dotted name', async ({ app, screen, api, disk, sandbox }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/')
  await fromSelectProject(screen, 'New Project')
  const dialog = screen.getByRole('dialog', 'New Project')
  const create = dialog.getByRole('button', 'Create Project')

  await expect(create).toBeDisabled()
  await dialog.getByLabel('Name').fill('   ')
  await expect(create).toBeDisabled()
  await dialog.getByLabel('Name').fill('handbook')
  await expect(create).toBeDisabled()

  await dialog.getByLabel('Location').fill(sandbox.projectsDir)
  await create.tap()
  await expect(dialog.getByRole('alert')).toHaveText('handbook already exists.')
  await expect(dialog).toBeVisible()

  await dialog.getByLabel('Name').fill('.hidden')
  await create.tap()
  await expect(dialog.getByRole('alert')).toHaveText('A project name cannot start with a dot.')
  await expect(dialog).toBeVisible()
  expect(await disk.list('projects')).toEqual(['handbook'])
})

test('a new project made in a chosen location is made there and opened', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  const elsewhere = join(sandbox.root, 'elsewhere')
  await mkdir(elsewhere, { recursive: true })
  await writeFile(sandbox.chosenFolder, `${elsewhere}\n`)
  await app.open('/')
  await fromSelectProject(screen, 'New Project')
  const dialog = screen.getByRole('dialog', 'New Project')
  await dialog.getByLabel('Name').fill('vault')
  await dialog.getByRole('button', 'Choose…').tap()
  await expect(dialog.getByLabel('Location')).toHaveValue(elsewhere)
  await dialog.getByRole('button', 'Create Project').tap()

  await expect(dialog).toBeHidden()
  expect(await listedProjects(screen)).toEqual(['vault'])
  expect(await disk.exists('elsewhere/vault/.brood')).toBe(true)
})

test('a new project whose location is missing or already holds its name is refused and nothing is made', async ({
  app,
  screen,
  api,
  sandbox,
  disk,
}) => {
  await api.createProfile()
  const elsewhere = join(sandbox.root, 'elsewhere')
  await mkdir(join(elsewhere, 'vault'), { recursive: true })
  await writeFile(join(elsewhere, 'vault', 'mine.md'), 'mine')
  await app.open('/')
  await fromSelectProject(screen, 'New Project')
  const dialog = screen.getByRole('dialog', 'New Project')
  await dialog.getByLabel('Name').fill('vault')

  await dialog.getByLabel('Location').fill(join(sandbox.root, 'missing'))
  await dialog.getByRole('button', 'Create Project').tap()
  await expect(dialog.getByRole('alert')).toContainText('There is no folder at')

  await dialog.getByLabel('Location').fill(elsewhere)
  await dialog.getByRole('button', 'Create Project').tap()
  await expect(dialog.getByRole('alert')).toHaveText('vault already exists.')
  expect(await disk.list('elsewhere/vault')).toEqual(['mine.md'])
  expect(await disk.exists('missing')).toBe(false)
})

test('cancelling the folder dialog from Open Project changes nothing', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/')
  await fromSelectProject(screen, 'Open Project')
  await expect(screen.getByText('handbook')).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['handbook'])
  expect(await disk.list('projects')).toEqual(['handbook'])
})

test('a folder chosen from Open Project opens where it stands, and deleting it removes the folder', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  const vault = join(sandbox.root, 'elsewhere', 'vault')
  await mkdir(join(vault, '.repos'), { recursive: true })
  await mkdir(join(vault, 'notes'), { recursive: true })
  await writeFile(sandbox.chosenFolder, `${vault}/\n`)
  await app.open('/')

  await fromSelectProject(screen, 'Open Project')
  await expect(screen.getByRole('treeitem', 'notes')).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['handbook', 'vault'])
  expect(await disk.exists('projects/vault')).toBe(false)

  await fromSelectProject(screen, 'Open Project')
  expect(await listedProjects(screen)).toEqual(['handbook', 'vault'])

  await chooseFromProjectsMenu(screen, 'Settings')
  const panel = screen.getByRole('tabpanel', 'Project')
  await expect(panel.getByText(vault)).toBeVisible()
  expect(await disk.exists('elsewhere/vault/.brood')).toBe(true)
  await panel.getByRole('button', 'Delete Project').tap()
  const confirm = screen.getByRole('dialog', 'Delete vault?')
  await confirm.getByLabel('Type vault to confirm').fill('vault')
  await confirm.getByRole('button', 'Delete Project').tap()
  await expect(panel.getByLabel('Name')).toHaveValue('handbook')
  expect(await disk.exists('elsewhere/vault')).toBe(false)
  expect(await disk.list('projects')).toEqual(['handbook'])
})

test('an opened folder that went away still lets the app load and can be deleted from its settings', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  const vault = join(sandbox.root, 'elsewhere', 'vault')
  await mkdir(join(vault, '.repos'), { recursive: true })
  await writeFile(sandbox.chosenFolder, vault)
  await app.open('/')
  await fromSelectProject(screen, 'Open Project')
  await expect(screen.getByText('vault')).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['handbook', 'vault'])
  await rm(vault, { recursive: true })

  await app.open('/')
  await expect(screen.getByText(`vault is no longer at ${vault}.`)).toBeVisible()
  await chooseFromProjectsMenu(screen, 'Settings')
  await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
  await screen.getByRole('dialog', 'Delete vault?').getByLabel('Type vault to confirm').fill('vault')
  await screen.getByRole('dialog', 'Delete vault?').getByRole('button', 'Delete Project').tap()
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('handbook')
  expect(await disk.list('projects')).toEqual(['handbook'])
})

test('a project whose folder cannot be read stays in config when deletion fails', async ({ api, backend, sandbox, disk }) => {
  await api.createProject('handbook')
  await chmod(sandbox.projectsDir, 0)
  let response: Response
  try {
    response = await fetch(`${backend.apiUrl}/api/projects?name=handbook`, { method: 'DELETE' })
  } finally {
    await chmod(sandbox.projectsDir, 0o755)
  }

  expect(response.status).toBe(500)
  expect(await api.request<{ project: string }>('GET', '/api/config')).toMatchObject({ project: 'handbook' })
  expect(await disk.exists('projects/handbook')).toBe(true)
})

test('Select Project lists the projects by name, marks the open one, and opens the one picked', async ({ app, screen, api }) => {
  await api.createProfile()
  for (const name of ['research', 'handbook', 'personal']) await api.createProject(name)
  await app.open('/')
  await chooseFromProjectsMenu(screen, 'Select Project')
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
  await expect(settings.getByText(join(sandbox.projectsDir, 'handbook'))).toBeVisible()
  await settings.getByLabel('Name').fill('notes')
  await settings.getByRole('button', 'Rename').tap()
  await expect(settings.getByRole('button', 'Rename')).toBeDisabled()
  await expect(settings.getByText(join(sandbox.projectsDir, 'notes'))).toBeVisible()
  expect(await disk.list('projects')).toEqual(['notes', 'research'])

  await settings.getByLabel('Name').fill('research')
  await settings.getByRole('button', 'Rename').tap()
  await expect(settings.getByRole('alert')).toHaveText('research already exists.')
  expect(await disk.list('projects')).toEqual(['notes', 'research'])

  await browser.reload()
  await expect(settings.getByLabel('Name')).toHaveValue('notes')

  await screen.getByRole('link', 'Back').tap()
  await expect(screen.getByText('notes')).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['notes', 'research'])
})

test('deleting a project from its settings opens the most recent other, and the last leaves no project', async ({ app, screen, api, disk }) => {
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
  expect(await disk.exists('projects/research')).toBe(false)
  expect(await disk.exists('projects/research/api')).toBe(false)
  expect(await disk.list('projects')).toEqual(['handbook'])

  await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
  await screen.getByRole('dialog', 'Delete handbook?').getByLabel('Type handbook to confirm').fill('handbook')
  await screen.getByRole('dialog', 'Delete handbook?').getByRole('button', 'Delete Project').tap()
  await expect(screen.getByRole('tab', 'Project')).toBeHidden()
  expect(await disk.list('projects')).toEqual([])
  await screen.getByRole('link', 'Back').tap()
  await expect(screen.getByText('No project')).toBeVisible()
})

test('the Choose button in New Project sits level with the Location field', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/')
  await fromSelectProject(screen, 'New Project')
  const dialog = screen.getByRole('dialog', 'New Project')
  const field = await dialog.getByLabel('Location').boundingBox()
  const button = await dialog.getByRole('button', 'Choose…').boundingBox()
  const centre = (box: typeof field) => box!.y + box!.height / 2
  expect(Math.abs(centre(button) - centre(field))).toBeLessThanOrEqual(0.5)
})

test('Open Project refuses a folder that does not hold .repos and leaves it as it is', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  const loose = join(sandbox.root, 'elsewhere', 'loose')
  await mkdir(loose, { recursive: true })
  await writeFile(join(loose, 'mine.md'), 'mine')
  await writeFile(sandbox.chosenFolder, loose)
  await app.open('/')

  await fromSelectProject(screen, 'Open Project')
  await expect(screen.getByText(`${loose} is not a brood project: it has no .repos folder.`).first()).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['handbook'])
  expect(await disk.list('elsewhere/loose')).toEqual(['mine.md'])
})

test('opening another profile keeps the open project, and every profile lists every project', async ({ app, screen, api }) => {
  await api.createProfile('work')
  await api.createProject('handbook')
  await api.createProfile('you')
  await api.createProject('diary')
  await app.open('/')
  expect(await listedProjects(screen)).toEqual(['diary', 'handbook'])

  await screen.getByRole('button', 'Profiles').tap()
  await screen.getByRole('menuitem', 'Select Profile').tap()
  await screen.getByRole('menuitem', 'work').tap()
  await expect(screen.getByRole('group', 'Profile').getByText('work')).toBeVisible()
  await expect(screen.getByText('diary')).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['diary', 'handbook'])
  expect((await api.request<{ project: string }>('GET', '/api/config')).project).toBe('diary')
})

test('a project moved outside brood opens again from its new folder under its own name', async ({ app, screen, api, sandbox }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.createProject('research')
  const moved = join(sandbox.root, 'elsewhere', 'handbook')
  await mkdir(join(sandbox.root, 'elsewhere'), { recursive: true })
  await rename(join(sandbox.projectsDir, 'handbook'), moved)
  await writeFile(sandbox.chosenFolder, moved)
  await app.open('/')

  await fromSelectProject(screen, 'Open Project')
  await expect(screen.getByText('handbook')).toBeVisible()
  expect(await listedProjects(screen)).toEqual(['handbook', 'research'])
  expect((await api.request<{ project: string }>('GET', '/api/config')).project).toBe('handbook')
})
