import { chmod, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'

interface SavedProfile {
  name: string
  color: string
  theme: string
}

type Disk = Parameters<Parameters<typeof test>[1]>[0]['disk']

const savedProfile = async (disk: Disk, name = 'you') =>
  (await disk.readJson<{ profiles: SavedProfile[] }>('userData/config.json')).profiles.find((profile) => profile.name === name)

test('settings open from the profile menu on the account and from the project menu on the project, without the sidebar', async ({
  app,
  screen,
  api,
  browser,
}) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/')

  await screen.getByRole('button', 'Profiles').tap()
  await screen.getByRole('menuitem', 'Settings').tap()
  await expect(screen.getByRole('tab', 'Account')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tabpanel', 'Account')).toBeVisible()
  await expect(screen.getByRole('button', 'Projects')).toBeHidden()

  await screen.getByRole('link', 'Back').tap()
  await expect(browser).toHaveURL('/')
  await expect(screen.getByRole('tabpanel')).toBeHidden()

  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Settings').tap()
  await expect(screen.getByRole('tab', 'Project')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('handbook')
})

test('with no project open there is no project section', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/settings?section=project')
  await expect(screen.getByRole('tab', 'Account')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'Project')).toBeHidden()
})

test('picking a theme repaints the app, is saved on the profile and outlives a reload', async ({ app, screen, api, disk, browser }) => {
  await api.createProfile()
  await app.open('/settings?section=appearance')
  const ground = () => browser.evaluate(() => getComputedStyle(document.body).backgroundColor)
  await expect(screen.getByRole('radio', 'Sand')).toHaveAttribute('aria-checked', 'true')
  await expect.poll(ground).toBe('rgb(246, 240, 228)')

  await screen.getByRole('radio', 'Ink').tap()
  await expect(screen.getByRole('radio', 'Ink')).toHaveAttribute('aria-checked', 'true')
  await expect.poll(ground).toBe('rgb(10, 10, 9)')
  expect((await savedProfile(disk))?.theme).toBe('ink')

  await browser.reload()
  await expect(screen.getByRole('radio', 'Ink')).toHaveAttribute('aria-checked', 'true')
  await expect.poll(ground).toBe('rgb(10, 10, 9)')
})

test('each profile carries its own theme', async ({ app, screen, api }) => {
  await api.createProfile('you')
  await api.createProfile('work')
  await api.request('PUT', '/api/profiles', { from: 'work', name: 'work', color: '#22d3ee', theme: 'groovy' })
  await app.open('/settings?section=appearance')
  await expect(screen.getByRole('radio', 'Groovy')).toHaveAttribute('aria-checked', 'true')

  await screen.getByRole('button', 'Profiles').tap()
  await screen.getByRole('menuitem', 'Select Profile').tap()
  await screen.getByRole('menuitemradio', 'you').tap()
  await expect(screen.getByRole('radio', 'Sand')).toHaveAttribute('aria-checked', 'true')
})

test('a new profile is made from under Select Profile', async ({ app, screen, api, disk }) => {
  await api.createProfile('you')
  await app.open('/settings?section=appearance')
  await screen.getByRole('button', 'Profiles').tap()
  await expect(screen.getByRole('menu', 'Profiles').getByRole('menuitem', 'New Profile')).toBeHidden()
  await screen.getByRole('menuitem', 'Select Profile').tap()
  await screen.getByRole('menuitem', 'New Profile').tap()
  await screen.getByRole('dialog', 'New Profile').getByLabel('Name').fill('work')
  await screen.getByRole('button', 'Create Profile').tap()
  await expect(screen.getByRole('group', 'Profile').getByText('work')).toBeVisible()
  expect(await savedProfile(disk, 'work')).toBeDefined()
})

test('picking a colour saves it on the profile', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await app.open('/settings?section=appearance')
  const colors = screen.getByRole('radiogroup', 'Color')
  await expect(colors.getByRole('radio', '#c084fc')).toHaveAttribute('aria-checked', 'true')

  await colors.getByRole('radio', '#22d3ee').tap()
  await expect(colors.getByRole('radio', '#22d3ee')).toHaveAttribute('aria-checked', 'true')
  expect((await savedProfile(disk))?.color).toBe('#22d3ee')
})

test('renaming the profile saves the new name and keeps it open, and a taken name changes nothing', async ({ app, screen, api, disk }) => {
  await api.createProfile('work')
  await api.createProfile('you')
  await app.open('/settings')
  const account = screen.getByRole('tabpanel', 'Account')
  await expect(account.getByLabel('Name')).toHaveValue('you')
  await expect(account.getByRole('button', 'Rename')).toBeDisabled()

  await account.getByLabel('Name').fill('ada')
  await account.getByRole('button', 'Rename').tap()
  await expect(screen.getByText('ada', { exact: true })).toBeVisible()
  const config = await disk.readJson<{ profile: string; profiles: SavedProfile[] }>('userData/config.json')
  expect(config.profile).toBe('ada')
  expect(config.profiles.map((profile) => profile.name)).toEqual(['work', 'ada'])

  await account.getByLabel('Name').fill('work')
  await account.getByRole('button', 'Rename').tap()
  await expect(account.getByRole('alert')).toHaveText('work already exists.')
  expect((await disk.readJson<{ profile: string }>('userData/config.json')).profile).toBe('ada')
})

test('deleting all data removes the projects, keeps what brood does not own, and asks for a profile again', async ({
  app,
  screen,
  api,
  disk,
  browser,
  sandbox,
}) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.createRepo('api')
  await writeFile(join(sandbox.homeDir, '.keep'), 'mine')
  await app.open('/settings')

  await screen.getByRole('button', 'Delete All Data…').tap()
  const confirm = screen.getByRole('dialog', 'Delete all data?')
  await confirm.getByRole('button', 'Close').tap()
  expect(await disk.list('home')).toEqual(['.keep', 'handbook'])

  await screen.getByRole('button', 'Delete All Data…').tap()
  await expect(confirm.getByRole('button', 'Delete All Data')).toBeDisabled()
  await confirm.getByLabel('Type delete all data to confirm').fill('delete all data')
  await confirm.getByRole('button', 'Delete All Data').tap()
  await expect(screen.getByRole('dialog', 'Welcome to Brood')).toBeVisible()
  await expect(browser).toHaveURL('/')
  expect(await disk.list('home')).toEqual(['.keep'])
  expect(await disk.read('home/.keep')).toBe('mine')
  expect(await disk.readJson('userData/config.json')).toEqual({
    profile: null,
    project: null,
    recentProjects: [],
    profiles: [],
    linkedProjects: [],
    repoCheckouts: {},
  })
  expect(await disk.read('userData/User/settings.json')).toBe('{}\n')
})

test('a profile saved before themes existed opens on sand with its colour kept', async ({ app, screen, sandbox, backend, disk }) => {
  await writeFile(
    join(sandbox.userDataDir, 'config.json'),
    JSON.stringify({ profile: 'you', project: null, recentProjects: [], profiles: [{ name: 'you', color: '#22d3ee' }] }),
  )
  await backend.restart()
  await app.open('/settings?section=appearance')
  await expect(screen.getByRole('radio', 'Sand')).toHaveAttribute('aria-checked', 'true')
  await expect(screen.getByRole('radiogroup', 'Color').getByRole('radio', '#22d3ee')).toHaveAttribute('aria-checked', 'true')

  await screen.getByRole('radio', 'Ink').tap()
  await expect(screen.getByRole('radio', 'Ink')).toHaveAttribute('aria-checked', 'true')
  expect(await savedProfile(disk)).toMatchObject({ name: 'you', color: '#22d3ee', theme: 'ink' })
})

test('a delete the disk refuses says why on the settings page and leaves the project open', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/settings?section=project')
  // The home is made read-only so the project folder cannot be unlinked from it; it is made writable again so the sandbox can be removed.
  await chmod(sandbox.homeDir, 0o555)
  try {
    await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
    await screen.getByRole('dialog', 'Delete handbook?').getByLabel('Type handbook to confirm').fill('handbook')
    await screen.getByRole('dialog', 'Delete handbook?').getByRole('button', 'Delete Project').tap()
    await expect(screen.getByRole('tabpanel', 'Project').getByRole('alert')).toContainText('permission denied')
  } finally {
    await chmod(sandbox.homeDir, 0o755)
  }
  expect(await disk.exists('home/handbook')).toBe(true)
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('handbook')
})

interface SavedAgentCommands {
  agentCommands: Record<string, string>
}

const savedAgentCommands = async (disk: Disk) =>
  (await disk.readJson<{ profiles: (SavedProfile & SavedAgentCommands)[] }>('userData/config.json')).profiles.find((profile) => profile.name === 'you')
    ?.agentCommands

test('each terminal agent is listed with the line it runs, its default until one is written', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/settings?section=agents')
  const panel = screen.getByRole('tabpanel', 'Agents')

  await expect(panel.getByText('Claude Code')).toBeVisible()
  await expect(panel.getByText('claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"')).toBeVisible()
  await expect(panel.getByText('Muse Code')).toBeVisible()
  await expect(panel.getByText('muse --yolo -c mcpServers.brood.url="\\"$BROOD_MCP_URL\\"" "$BROOD_BRIEF_MUSE"')).toBeVisible()
  await expect(panel.getByText('Codex')).toBeVisible()
  await expect(panel.getByText('codex --yolo -c mcp_servers.brood.url="$BROOD_MCP_URL" -c developer_instructions="$BROOD_BRIEF_TOML"')).toBeVisible()
  await expect(panel.getByText('Default')).toHaveCount(3)
})

test("an agent's edit dialog says where its shell holds brood's brief and tools", async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/settings?section=agents')

  await screen.getByRole('tabpanel', 'Agents').getByRole('button', 'Options for Codex').click()
  await screen.getByRole('menuitem', 'Edit agent').click()
  await expect(screen.getByText(/holds brood's brief in \$BROOD_BRIEF, and where brood's tools are in \$BROOD_MCP_URL and \$BROOD_MCP_CONFIG/)).toBeVisible()
})

test("an agent's line is edited from its menu, saved on the profile, and reset to the default", async ({ app, screen, api, disk, browser }) => {
  await api.createProfile()
  await app.open('/settings?section=agents')
  const panel = screen.getByRole('tabpanel', 'Agents')

  await panel.getByRole('button', 'Options for Claude Code').click()
  await screen.getByRole('menuitem', 'Edit agent').click()
  await screen.getByLabel('Command').fill('claude --model opus')
  await screen.getByRole('button', 'Save').click()

  await expect(panel.getByText('claude --model opus')).toBeVisible()
  await expect(panel.getByText('Default')).toHaveCount(2)
  await expect.poll(async () => (await savedAgentCommands(disk))?.claude).toBe('claude --model opus')

  await browser.reload()
  await expect(panel.getByText('claude --model opus')).toBeVisible()

  await panel.getByRole('button', 'Options for Claude Code').click()
  await screen.getByRole('menuitem', 'Reset to default').click()
  await expect(panel.getByText('claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"')).toBeVisible()
  await expect.poll(async () => (await savedAgentCommands(disk))?.claude).toBeUndefined()
})
