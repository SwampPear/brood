import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../../fixtures/brood.ts'

const connectionsFile = 'userData/connectors.json'
const reviews = (active: boolean) =>
  `---\nactive: ${active}\nnodes:\n  opened: {trigger: {github: {"on": pull_request, repo: o/r}}}\n  agent: {after: [opened], agent: review}\n---\n`

// Claude's line stands in for the agent: it writes what started it to a file, with true to take the task brood puts after the line.
test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: `printf '%s' "$BROOD_EVENT" > event.json; true` },
  })
  const agents = join(sandbox.projectsDir, 'p', 'agents')
  await mkdir(agents, { recursive: true })
  await writeFile(join(agents, 'review.md'), '---\nterminalAgent: claude\n---\nreview it\n')
})

test('a GitHub token is connected in settings under its account, survives a restart, and is forgotten on Disconnect', async ({
  app,
  screen,
  browser,
  backend,
  disk,
  gitHub,
}) => {
  await app.open('/settings?section=connectors')
  const panel = screen.getByRole('tabpanel', 'Connectors')
  await panel.getByLabel('GitHub token').fill('wrong-token')
  await panel.getByRole('button', 'Connect').tap()
  await expect(panel.getByRole('alert')).toHaveText('GitHub does not take this token.')
  expect(await disk.exists(connectionsFile)).toBe(false)

  await panel.getByLabel('GitHub token').fill(gitHub.token)
  await panel.getByRole('button', 'Connect').tap()
  await expect(panel.getByText('octotester')).toBeVisible()
  await expect(panel.getByRole('alert')).toHaveCount(0)
  expect(await disk.readJson(connectionsFile)).toEqual({ github: { token: gitHub.token, account: 'octotester' } })

  await backend.restart()
  await browser.reload()
  await panel.getByRole('button', 'Disconnect').tap()
  await expect(panel.getByLabel('GitHub token')).toBeVisible()
  expect(await disk.readJson(connectionsFile)).toEqual({})
})

test('pull requests opened together each start a run, one after the other', async ({ app, screen, api, sandbox, gitHub }) => {
  await api.request('PUT', '/api/connectors/github', { token: gitHub.token })
  const automations = join(sandbox.projectsDir, 'p', 'automations')
  await mkdir(automations, { recursive: true })
  await writeFile(join(automations, 'reviews.md'), reviews(true))
  await expect.poll(() => gitHub.polls()).toBeGreaterThan(0)
  gitHub.openPullRequest('First')
  gitHub.openPullRequest('Second')

  const started = async () => {
    const { runs } = await api.request('GET', '/api/automations')
    return runs.map((run: { event: { subject: string }; outcome: string }) => `${run.event.subject} ${run.outcome}`)
  }
  await expect.poll(started).toEqual(['o/r#2 — https://github.com/o/r/pull/2 ended', 'o/r#1 — https://github.com/o/r/pull/1 ended'])
  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'reviews').tap()
  await expect(screen.getByRole('tabpanel', 'reviews').getByLabel('agent node, ended')).toBeVisible()
})

test('a pull request opened on GitHub starts the automation its trigger is in, which is told which one', async ({
  app,
  screen,
  api,
  disk,
  gitHub,
}) => {
  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()
  const panel = screen.getByRole('tabpanel', 'Untitled')
  await panel.getByRole('button', 'Add Node').tap()
  await expect(screen.getByRole('menuitem', 'Manual')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'GitHub')).toHaveCount(0)

  gitHub.openPullRequest('Opened before anybody watched')
  await api.request('PUT', '/api/connectors/github', { token: gitHub.token })
  await screen.getByRole('menuitem', 'GitHub').tap()
  await screen.getByRole('menuitem', 'New Pull Request').tap()
  const repo = panel.getByLabel('trigger node').getByRole('textbox', 'Repo')
  await repo.fill('o/r')
  await repo.press('Enter')
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await panel.getByRole('switch', 'Active').tap()
  await expect
    .poll(() => disk.exists('projects/p/automations/Untitled.md').then((there) => there && disk.read('projects/p/automations/Untitled.md')))
    .toBe(
      '---\nactive: true\nnodes:\n  trigger: {trigger: {github: {"on": pull_request, repo: o/r}}}\n  agent: {after: [trigger], agent: review}\n---\n',
    )

  await expect.poll(() => gitHub.polls()).toBeGreaterThan(0)
  gitHub.openPullRequest('Fix the watcher')
  await expect(panel.getByLabel('agent node, ended')).toBeVisible()
  await expect(panel.getByText("This automation's file changed")).toHaveCount(0)

  const subject = 'o/r#2 — https://github.com/o/r/pull/2'
  const { runs } = await api.request('GET', '/api/automations')
  expect(runs).toHaveLength(1)
  expect(runs[0].event).toEqual({ kind: 'github', subject })
  expect(await disk.read('projects/p/event.json')).not.toContain('Fix the watcher')
  expect(await disk.read('projects/p/.brood/automations/runs.json')).not.toContain('Fix the watcher')
  expect((await disk.readJson<{ handoffs: unknown }>('projects/p/event.json')).handoffs).toEqual([{ step: 'trigger', note: subject }])

  await api.request('DELETE', '/api/connectors/github')
  await expect(panel.getByRole('alert')).toHaveText('The trigger "trigger": GitHub is not connected: connect it in Settings, under Connectors.')
})

test('an issue opened on GitHub starts the automation on new issues, and a pull request does not', async ({ app, screen, api, disk, gitHub }) => {
  await api.request('PUT', '/api/connectors/github', { token: gitHub.token })
  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()
  const panel = screen.getByRole('tabpanel', 'Untitled')
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'GitHub').tap()
  await screen.getByRole('menuitem', 'New Issue').tap()
  const trigger = panel.getByLabel('trigger node')
  await expect(trigger.getByText('New issue in')).toBeVisible()
  await trigger.getByRole('textbox', 'Repo').fill('o/r')
  await trigger.getByRole('textbox', 'Repo').press('Enter')
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await panel.getByRole('switch', 'Active').tap()
  await expect
    .poll(() => disk.exists('projects/p/automations/Untitled.md').then((there) => there && disk.read('projects/p/automations/Untitled.md')))
    .toBe('---\nactive: true\nnodes:\n  trigger: {trigger: {github: {"on": issue, repo: o/r}}}\n  agent: {after: [trigger], agent: review}\n---\n')

  await expect.poll(() => gitHub.polls()).toBeGreaterThan(0)
  gitHub.openPullRequest('Not an issue')
  gitHub.openIssue('The watcher is broken')
  await expect(panel.getByLabel('agent node, ended')).toBeVisible()
  const { runs } = await api.request('GET', '/api/automations')
  expect(runs.map((run: { event: object }) => run.event)).toEqual([{ kind: 'github', subject: 'o/r#2 — https://github.com/o/r/issues/2' }])
  expect(await disk.read('projects/p/event.json')).not.toContain('The watcher is broken')
})

test('an automation on GitHub says GitHub is not connected, and still switches on and off and runs by hand', async ({
  app,
  screen,
  disk,
  sandbox,
}) => {
  const automations = join(sandbox.projectsDir, 'p', 'automations')
  await mkdir(automations, { recursive: true })
  await writeFile(join(automations, 'reviews.md'), reviews(true))
  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'reviews').tap()
  const panel = screen.getByRole('tabpanel', 'reviews')
  const notConnected = 'The trigger "opened": GitHub is not connected: connect it in Settings, under Connectors.'
  await expect(panel.getByRole('alert')).toHaveText(notConnected)

  await panel.getByRole('switch', 'Active').tap()
  await expect.poll(() => disk.read('projects/p/automations/reviews.md')).toBe(reviews(false))
  await panel.getByRole('switch', 'Active').tap()
  await expect.poll(() => disk.read('projects/p/automations/reviews.md')).toBe(reviews(true))
  await panel.getByRole('button', 'Run').tap()
  await expect(panel.getByLabel('agent node, ended')).toBeVisible()
  await expect(panel.getByRole('alert')).toHaveText(notConnected)
})

test('a token GitHub stops taking is told on the automation and in settings until it is replaced, which misses nothing opened meanwhile', async ({ app, screen, api, sandbox, gitHub }) => {
  await api.request('PUT', '/api/connectors/github', { token: gitHub.token })
  const automations = join(sandbox.projectsDir, 'p', 'automations')
  await mkdir(automations, { recursive: true })
  await writeFile(join(automations, 'reviews.md'), reviews(true))
  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'reviews').tap()
  const automation = screen.getByRole('tabpanel', 'reviews')
  await expect.poll(() => gitHub.polls()).toBeGreaterThan(0)
  await expect(automation.getByRole('alert')).toHaveCount(0)
  gitHub.replaceToken()
  await expect(automation.getByRole('alert')).toHaveText('The trigger "opened": polling o/r: GitHub does not take this token.')

  await app.open('/settings?section=connectors')
  const settings = screen.getByRole('tabpanel', 'Connectors')
  await expect(settings.getByRole('alert')).toHaveText('GitHub no longer takes this token: paste a new one.')
  gitHub.openPullRequest('Opened while the token was refused')
  await settings.getByLabel('GitHub token').fill(gitHub.token)
  await settings.getByRole('button', 'Connect').tap()
  await expect(settings.getByText('octotester')).toBeVisible()
  await expect(settings.getByRole('alert')).toHaveCount(0)

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'reviews').tap()
  await expect(automation.getByLabel('agent node, ended')).toBeVisible()
  await expect(automation.getByRole('alert')).toHaveCount(0)
})
