import { chmod, cp, mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { expect } from 'e2e'
import { test, type Disk } from '../../fixtures/brood.ts'
import { git, type Screen } from '../../fixtures/helpers.ts'

interface SavedProfile {
  name: string
  color: string
  theme: string
  terminalAgentCommands: Record<string, string>
}

const savedProfile = async (disk: Disk, name = 'you') =>
  (await disk.readJson<{ profiles: SavedProfile[] }>('userData/config.json')).profiles.find((profile) => profile.name === name)

test('settings open from the profile menu on general and from the project menu on the project, without the sidebar', async ({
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
  await expect(screen.getByRole('tab', 'Profile')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tabpanel', 'Profile')).toBeVisible()
  await expect(screen.getByRole('button', 'Projects')).toBeHidden()

  await screen.getByRole('link', 'Back').tap()
  await expect(browser).toHaveURL('/')
  await expect(screen.getByRole('tabpanel')).toBeHidden()

  await screen.getByRole('button', 'Projects').tap()
  await screen.getByRole('menuitem', 'Settings').tap()
  await expect(browser).toHaveURL('/settings/project?section=project')
  await expect(screen.getByRole('tab', 'Project')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('handbook')
  await expect(screen.getByRole('tab', 'Profile')).toBeHidden()
})

test('the project settings page holds the project and its repos, and the profile settings page holds neither', async ({ app, screen, api }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })

  await app.open('/settings/project')
  const projectSidebar = screen.getByRole('navigation', 'Project Settings')
  await expect(projectSidebar.getByRole('heading')).toHaveText(['Project', 'Repos'])
  await expect(projectSidebar.getByRole('tab')).toHaveText(['Project', 'api'])

  await app.open('/settings')
  const profileSidebar = screen.getByRole('navigation', 'Settings')
  await expect(profileSidebar.getByRole('tab', 'Profile')).toBeVisible()
  await expect(profileSidebar.getByRole('tab', 'Project')).toBeHidden()
  await expect(profileSidebar.getByRole('tab', 'api')).toBeHidden()
})

test('the project settings page with no project open says so', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/settings/project')
  await expect(screen.getByText('No project is open.')).toBeVisible()
  await expect(screen.getByRole('navigation', 'Project Settings')).toBeHidden()
})

test('with no project open there is no project section', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/settings?section=project')
  await expect(screen.getByRole('tab', 'Profile')).toHaveAttribute('aria-selected', 'true')
  await expect(screen.getByRole('tab', 'Project')).toBeHidden()
})

test('a theme picked and saved repaints the app, is saved on the profile and outlives a reload', async ({ app, screen, api, disk, browser }) => {
  await api.createProfile()
  await app.open('/settings?section=general')
  const ground = () => browser.evaluate(() => getComputedStyle(document.body).backgroundColor)
  await expect(screen.getByRole('radio', 'Sand')).toHaveAttribute('aria-checked', 'true')
  await expect.poll(ground).toBe('rgb(246, 240, 228)')

  await screen.getByRole('radio', 'Ink').tap()
  await expect(screen.getByRole('radio', 'Ink')).toHaveAttribute('aria-checked', 'true')
  expect((await savedProfile(disk))?.theme).toBe('sand')
  await screen.getByRole('button', 'Save').tap()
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
  await app.open('/settings?section=general')
  await expect(screen.getByRole('radio', 'Groovy')).toHaveAttribute('aria-checked', 'true')

  await screen.getByRole('button', 'Profiles').tap()
  await screen.getByRole('menuitem', 'Select Profile').tap()
  await screen.getByRole('menuitem', 'you').tap()
  await expect(screen.getByRole('radio', 'Sand')).toHaveAttribute('aria-checked', 'true')
})

test('Select Profile lists every profile but the one that is open', async ({ app, screen, api }) => {
  await api.createProfile('work')
  await api.createProfile('you')
  await app.open('/settings')
  await screen.getByRole('button', 'Profiles').tap()
  await screen.getByRole('menuitem', 'Select Profile').tap()
  await expect(screen.getByRole('menuitem', 'work')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'you')).toBeHidden()
})

test('a new profile is made from under Select Profile', async ({ app, screen, api, disk }) => {
  await api.createProfile('you')
  await app.open('/settings?section=general')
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
  await app.open('/settings?section=general')
  const colors = screen.getByRole('radiogroup', 'Color')
  await expect(colors.getByRole('radio', '#c084fc')).toHaveAttribute('aria-checked', 'true')

  await colors.getByRole('radio', '#22d3ee').tap()
  await expect(colors.getByRole('radio', '#22d3ee')).toHaveAttribute('aria-checked', 'true')
  await screen.getByRole('button', 'Save').tap()
  await expect.poll(async () => (await savedProfile(disk))?.color).toBe('#22d3ee')
})

test('renaming the profile saves the new name and keeps it open, and a taken name changes nothing', async ({ app, screen, api, disk }) => {
  await api.createProfile('work')
  await api.createProfile('you')
  await app.open('/settings')
  const account = screen.getByRole('tabpanel', 'Profile')
  await expect(account.getByLabel('Name')).toHaveValue('you')
  await expect(account.getByRole('button', 'Save')).toBeDisabled()

  await account.getByLabel('Name').fill('ada')
  await account.getByRole('button', 'Save').tap()
  await expect(screen.getByText('ada', { exact: true })).toBeVisible()
  const config = await disk.readJson<{ profile: string; profiles: SavedProfile[] }>('userData/config.json')
  expect(config.profile).toBe('ada')
  expect(config.profiles.map((profile) => profile.name)).toEqual(['work', 'ada'])

  await account.getByLabel('Name').fill('work')
  await account.getByRole('button', 'Save').tap()
  await expect(account.getByRole('alert')).toHaveText('work already exists.')
  expect((await disk.readJson<{ profile: string }>('userData/config.json')).profile).toBe('ada')
})

test('deleting the profile removes only the profile and opens the next one', async ({ app, screen, api, disk, browser, sandbox }) => {
  await api.createProfile('work')
  await api.createProfile('you')
  await api.createProject('handbook')
  await app.open('/settings')

  await screen.getByRole('button', 'Delete Profile…').tap()
  const confirm = screen.getByRole('dialog', 'Delete you?')
  await expect(confirm.getByRole('textbox')).toHaveCount(0)
  await confirm.getByRole('button', 'Delete Profile').tap()
  await expect(browser).toHaveURL('/')
  await expect(screen.getByRole('group', 'Profile').getByText('work')).toBeVisible()
  expect(await disk.list('projects')).toEqual(['handbook'])
  const config = await disk.readJson<{ profile: string; openProject: string; profiles: SavedProfile[] }>('userData/config.json')
  expect(config.profile).toBe('work')
  expect(config.openProject).toBe(join(sandbox.projectsDir, 'handbook'))
  expect(config.profiles.map((profile) => profile.name)).toEqual(['work'])
})

test('a profile saved before themes existed opens on sand with its colour kept', async ({ app, screen, sandbox, backend, disk }) => {
  await writeFile(join(sandbox.userDataDir, 'config.json'), JSON.stringify({ profile: 'you', profiles: [{ name: 'you', color: '#22d3ee' }] }))
  await backend.restart()
  await app.open('/settings?section=general')
  await expect(screen.getByRole('radio', 'Sand')).toHaveAttribute('aria-checked', 'true')
  await expect(screen.getByRole('radiogroup', 'Color').getByRole('radio', '#22d3ee')).toHaveAttribute('aria-checked', 'true')

  await screen.getByRole('radio', 'Ink').tap()
  await screen.getByRole('button', 'Save').tap()
  await expect.poll(async () => (await savedProfile(disk))?.theme).toBe('ink')
  expect(await savedProfile(disk)).toMatchObject({ name: 'you', color: '#22d3ee', theme: 'ink' })
})

test('a delete the disk refuses says why on the settings page and leaves the project open', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/settings/project?section=project')
  // The home is made read-only so the project folder cannot be unlinked from it; it is made writable again so the sandbox can be removed.
  await chmod(sandbox.projectsDir, 0o555)
  try {
    await screen.getByRole('tabpanel', 'Project').getByRole('button', 'Delete Project').tap()
    await screen.getByRole('dialog', 'Delete handbook?').getByLabel('Type handbook to confirm').fill('handbook')
    await screen.getByRole('dialog', 'Delete handbook?').getByRole('button', 'Delete Project').tap()
    await expect(screen.getByRole('tabpanel', 'Project').getByRole('alert')).toContainText('permission denied')
  } finally {
    await chmod(sandbox.projectsDir, 0o755)
  }
  expect(await disk.exists('projects/handbook')).toBe(true)
  await expect(screen.getByRole('tabpanel', 'Project').getByLabel('Name')).toHaveValue('handbook')
})

const savedTerminalAgentCommands = async (disk: Disk) => (await savedProfile(disk))?.terminalAgentCommands

test('each terminal agent is listed with the line it runs, its default until one is written', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/settings?section=agents')
  const panel = screen.getByRole('tabpanel', 'Terminal Agents')

  await expect(panel.getByText('Claude Code')).toBeVisible()
  await expect(
    panel.getByText('claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"'),
  ).toBeVisible()
  await expect(panel.getByText('Muse Code')).toBeVisible()
  await expect(panel.getByText('muse --yolo -c mcpServers.brood.url="\\"$BROOD_MCP_URL\\"" "$BROOD_BRIEF_MUSE"')).toBeVisible()
  await expect(panel.getByText('Codex')).toBeVisible()
  await expect(panel.getByText('codex --yolo -c mcp_servers.brood.url="$BROOD_MCP_URL" -c developer_instructions="$BROOD_BRIEF_TOML"')).toBeVisible()
  await expect(panel.getByText('Default')).toHaveCount(3)
})

test("an agent's edit dialog is its command alone, with no description", async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/settings?section=agents')

  await screen.getByRole('tabpanel', 'Terminal Agents').getByRole('button', 'Options for Codex').click()
  await screen.getByRole('menuitem', 'Edit Terminal Agent').click()
  const dialog = screen.getByRole('dialog', 'Edit Codex')
  await expect(dialog.getByLabel('Command')).toBeVisible()
  await expect(dialog).not.toHaveAttribute('aria-describedby')
})

test("an agent's line is edited from its menu, saved on the profile, and reset to the default", async ({ app, screen, api, disk, browser }) => {
  await api.createProfile()
  await app.open('/settings?section=agents')
  const panel = screen.getByRole('tabpanel', 'Terminal Agents')

  await panel.getByRole('button', 'Options for Claude Code').click()
  await expect(screen.getByRole('menuitem', 'Reset to Default')).toBeHidden()
  await screen.getByRole('menuitem', 'Edit Terminal Agent').click()
  await screen.getByLabel('Command').fill('claude --model opus')
  await screen.getByRole('button', 'Save').click()

  await expect(panel.getByText('claude --model opus')).toBeVisible()
  await expect(panel.getByText('Default')).toHaveCount(2)
  await expect.poll(async () => (await savedTerminalAgentCommands(disk))?.claude).toBe('claude --model opus')

  await browser.reload()
  await expect(panel.getByText('claude --model opus')).toBeVisible()

  await panel.getByRole('button', 'Options for Claude Code').click()
  await screen.getByRole('menuitem', 'Reset to Default').click()
  await expect(
    panel.getByText('claude --dangerously-skip-permissions --mcp-config "$BROOD_MCP_CONFIG" --append-system-prompt "$BROOD_BRIEF"'),
  ).toBeVisible()
  await expect.poll(async () => (await savedTerminalAgentCommands(disk))?.claude).toBeUndefined()
})

test("an agent's edit dialog opens on the line it runs, and saving the default unchanged writes nothing", async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await app.open('/settings?section=agents')
  const panel = screen.getByRole('tabpanel', 'Terminal Agents')

  await panel.getByRole('button', 'Options for Codex').click()
  await screen.getByRole('menuitem', 'Edit Terminal Agent').click()
  await expect(screen.getByLabel('Command')).toHaveValue(
    'codex --yolo -c mcp_servers.brood.url="$BROOD_MCP_URL" -c developer_instructions="$BROOD_BRIEF_TOML"',
  )
  await screen.getByRole('button', 'Save').click()

  await expect(panel.getByText('Default')).toHaveCount(3)
  expect((await savedTerminalAgentCommands(disk))?.codex).toBeUndefined()
})

test('Sage is a theme that can be picked and is saved on the profile', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await app.open('/settings?section=general')
  await screen.getByRole('radio', 'Sage').tap()
  await expect(screen.getByRole('radio', 'Sage')).toHaveAttribute('aria-checked', 'true')
  await screen.getByRole('button', 'Save').tap()
  await expect.poll(async () => (await savedProfile(disk))?.theme).toBe('sage')
})

test('each theme is a row with even padding round its preview', async ({ app, screen, api, browser }) => {
  await api.createProfile()
  await app.open('/settings?section=general')
  const themes = screen.getByRole('radiogroup', 'Theme').getByRole('radio')
  const first = await themes.nth(0).boundingBox()
  const second = await themes.nth(1).boundingBox()
  expect(second!.x).toBe(first!.x)
  expect(second!.y).toBeGreaterThan(first!.y + first!.height - 1)
  const padding = await browser.evaluate(() => {
    const style = getComputedStyle(document.querySelector('[role="radiogroup"][aria-label="Theme"] [role="radio"]')!)
    return [style.paddingTop, style.paddingBottom, style.paddingLeft, style.paddingRight]
  })
  expect(new Set(padding).size).toBe(1)
})

test('the settings sidebar lists its sections under group headings', async ({ app, screen, api }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await app.open('/settings')
  const sidebar = screen.getByRole('navigation', 'Settings')
  await expect(sidebar.getByRole('tab', 'Profile')).toBeVisible()
  await expect(sidebar.getByRole('heading')).toHaveText(['General', 'Workflow'])
})

test('Profile settings caption the name field the way they caption the theme', async ({ app, screen, api, browser }) => {
  await api.createProfile()
  await app.open('/settings?section=general')
  await expect(screen.getByRole('tabpanel', 'Profile').getByLabel('Name')).toHaveValue('you')
  const [name, theme] = await browser.evaluate(() =>
    ['Name', 'Theme'].map((name) => {
      const panel = document.getElementById('settings-panel')!
      const caption = [...panel.querySelectorAll('div')].find((element) => element.firstChild?.textContent === name)!
      const { fontSize, fontWeight, color } = getComputedStyle(caption)
      return { className: caption.className, fontSize, fontWeight, color }
    }),
  )
  expect(name).toEqual(theme)
})

async function openRepoSettings(screen: Screen, name: string) {
  await screen.getByRole('treeitem', name).secondaryTap()
  await screen.getByRole('menuitem', 'Repo Settings').click()
}

test('a repo’s settings open from its row and show its origin and default branch, and a plain folder says it has no git', async ({
  app,
  screen,
  api,
  sandbox,
  browser,
}) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })
  await api.request('POST', '/api/repos', { name: 'docs' })
  git(join(sandbox.projectsDir, 'handbook', '.repos', 'api'), 'remote', 'add', 'origin', 'git@example.com:you/api.git')
  await app.open('/')

  await openRepoSettings(screen, 'api')
  await expect(browser).toHaveURL('/settings/project?section=repo%3Aapi')
  const panel = screen.getByRole('tabpanel', 'api')
  await expect(screen.getByRole('tab', 'api')).toHaveAttribute('aria-selected', 'true')
  await expect(panel.getByText('git@example.com:you/api.git')).toBeVisible()
  await expect(panel.getByText('main', { exact: true })).toBeVisible()

  await screen.getByRole('tab', 'docs').click()
  await expect(screen.getByRole('tabpanel', 'docs').getByText('Not a git repo.')).toBeVisible()
})

test('a repo’s settings the server cannot read say why', async ({ app, screen, api, browser }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })
  await browser.route(/\/api\/repos\/details\?/, (route) => route.fulfill({ status: 500, json: { error: 'git would not read api' } }))
  await app.open('/')

  await openRepoSettings(screen, 'api')
  await expect(screen.getByRole('tabpanel', 'api').getByRole('alert')).toHaveText('git would not read api')
})

test('renaming a repo in its settings moves its folder and its worktrees, and the sidebar follows', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })
  await api.request('POST', '/api/branches', { root: 'repo:api', name: 'feature' })
  await app.open('/')

  await openRepoSettings(screen, 'api')
  const panel = screen.getByRole('tabpanel', 'api')
  await panel.getByLabel('Name').fill('service')
  await panel.getByRole('button', 'Rename').click()

  await expect(screen.getByRole('tab', 'service')).toHaveAttribute('aria-selected', 'true')
  expect(await disk.exists('projects/handbook/.repos/api')).toBe(false)
  expect(await disk.exists('projects/handbook/.repos/service/README.md')).toBe(true)
  expect(git(join(sandbox.projectsDir, 'handbook', '.brood', 'worktrees', 'service', 'feature'), 'branch', '--show-current')).toBe('feature')

  await app.open('/')
  await screen.getByRole('treeitem', 'service', { exact: true }).click()
  await expect(screen.getByRole('treeitem', 'feature', { exact: true })).toBeVisible()
})

test('deleting a repo from its settings asks for its name, then takes its folder', async ({ app, screen, api, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.request('POST', '/api/repos', { name: 'r' })
  await app.open('/')

  await openRepoSettings(screen, 'r')
  await screen.getByRole('tabpanel', 'r').getByRole('button', 'Delete Repo').click()
  const confirm = screen.getByRole('dialog', 'Delete r?')
  await expect(confirm.getByRole('button', 'Delete Repo')).toBeDisabled()
  await confirm.getByLabel('Type r to confirm').fill('r')
  await confirm.getByRole('button', 'Delete Repo').click()

  await expect(screen.getByRole('tab', 'r')).toBeHidden()
  expect(await disk.exists('projects/handbook/.repos/r')).toBe(false)
})

test('the default branch is picked in a repo’s settings, saved, and new branches are cut from it', async ({ app, screen, api, sandbox, disk }) => {
  await api.createProfile()
  await api.createProject('handbook')
  await api.request('POST', '/api/repos', { name: 'api', git: 'local' })
  const repo = join(sandbox.projectsDir, 'handbook', '.repos', 'api')
  git(repo, 'branch', 'develop')
  await app.open('/')

  await openRepoSettings(screen, 'api')
  const panel = screen.getByRole('tabpanel', 'api')
  await panel.getByRole('button', 'Default Branch').click()
  await screen.getByRole('menuitemradio', 'develop').click()
  await expect(panel.getByRole('button', 'Default Branch')).toHaveText('develop')
  await expect
    .poll(async () => (await disk.readJson<{ repos: Record<string, { defaultBranch: string }> }>('userData/config.json')).repos)
    .toEqual({ [`${join(sandbox.projectsDir, 'handbook')}#api`]: { defaultBranch: 'develop' } })

  git(repo, 'commit', '--allow-empty', '-m', 'only on main')
  await api.request('POST', '/api/branches', { root: 'repo:api', name: 'feature' })
  expect(git(join(sandbox.projectsDir, 'handbook', '.brood', 'worktrees', 'api', 'feature'), 'rev-parse', 'HEAD')).toBe(
    git(repo, 'rev-parse', 'develop'),
  )
})

test("the extensions section under Workflow lists yours and the project's, and says why one is refused", async ({ app, screen, api, sandbox }) => {
  await api.createProfile()
  await api.createProject('handbook')
  const hello = fileURLToPath(new URL('../../../extensions/hello', import.meta.url))
  await cp(hello, join(sandbox.userDataDir, 'extensions', 'hello'), { recursive: true })
  await mkdir(join(sandbox.projectsDir, 'handbook', 'extensions', 'broken'), { recursive: true })
  await writeFile(join(sandbox.projectsDir, 'handbook', 'extensions', 'broken', 'brood.json'), '{')
  await app.open('/settings')

  await screen.getByRole('tablist', 'Workflow settings').getByRole('tab', 'Extensions').tap()
  const rows = screen.getByRole('tabpanel', 'Extensions').getByRole('listitem')
  await expect(rows).toHaveCount(4)
  await expect(rows.nth(2)).toContainText('Hello')
  await expect(rows.nth(2)).toContainText('Yours')
  await expect(rows.nth(3)).toContainText('broken')
  await expect(rows.nth(3)).toContainText('brood.json is not JSON that parses')
  await expect(rows.nth(3)).toContainText('Project')
})

test('the extensions section lists the ones brood ships with when no other is installed', async ({ app, screen, api }) => {
  await api.createProfile()
  await app.open('/settings?section=extensions')
  const rows = screen.getByRole('tabpanel', 'Extensions').getByRole('listitem')
  await expect(rows).toHaveCount(2)
  await expect(rows.nth(0)).toContainText('Charts')
  await expect(rows.nth(0)).toContainText('.chart files')
  await expect(rows.nth(0)).toContainText('Built in')
  await expect(rows.nth(1)).toContainText('Jupyter')
  await expect(rows.nth(1)).toContainText('.ipynb files')
  await expect(rows.nth(1)).toContainText('Built in')
})

