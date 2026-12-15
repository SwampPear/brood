import { mkdir, writeFile } from 'node:fs/promises'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test, type Disk } from '../../fixtures/brood.ts'

// Claude's line stands in for an agent that cannot go on without the person: it asks them, waits on its inbox for what they say, leaves that in a file, and hands off.
const askingTerminalAgent = [
  `curl -s "$BROOD_A2A_URL/ask" -d '{"question":"Drop the old table?"}' > /dev/null`,
  `curl -s "$BROOD_A2A_URL/inbox?wait_seconds=40" > heard.txt.part`,
  `mv heard.txt.part heard.txt`,
  `curl -s "$BROOD_A2A_URL/handoff" -d '{"note":"done"}' > /dev/null`,
].join('; ')

test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: askingTerminalAgent },
  })
  const project = join(sandbox.projectsDir, 'p')
  await mkdir(join(project, 'agents'), { recursive: true })
  await mkdir(join(project, 'automations'), { recursive: true })
  await writeFile(join(project, 'agents', 'migrate.md'), '---\nterminalAgent: claude\n---\nmigrate\n')
  await writeFile(join(project, 'automations', 'nightly.md'), '---\nactive: false\nnodes:\n  one: {agent: migrate}\n---\n')
})

const loggedStep = async (disk: Disk) => (await disk.readJson<{ steps: object[] }[]>('projects/p/.brood/automations/runs.json'))[0]?.steps[0]

test("a step's agent that asks the person shows in the inbox, and their answer there reaches it and is logged", async ({
  app,
  screen,
  api,
  disk,
}) => {
  await app.open('/')
  await screen.getByRole('button', 'Inbox').tap()
  const panel = screen.getByRole('tabpanel', 'Inbox')
  await expect(panel.getByText('No terminal agent is waiting on you.')).toBeVisible()

  await api.request('POST', '/api/automations/run', { name: 'nightly' })
  await expect(screen.getByRole('button', 'Inbox, 1 waiting')).toBeVisible()
  const waiting = panel.getByRole('listitem', 'nightly · one')
  await expect(waiting).toContainText('Drop the old table?')
  await expect
    .poll(() => loggedStep(disk))
    .toMatchObject({
      node: 'one',
      outcome: 'running',
      question: 'Drop the old table?',
    })

  await expect(screen.getByRole('button', 'Inbox, 1 waiting')).toBeVisible()
  await waiting.getByLabel('Answer one').fill('Yes, drop it.')
  await waiting.getByRole('button', 'Send').tap()

  await expect(panel.getByText('No terminal agent is waiting on you.')).toBeVisible()
  await expect(screen.getByRole('button', 'Inbox, 1 waiting')).not.toBeVisible()
  await expect
    .poll(() => disk.exists('projects/p/heard.txt').then((there) => there && disk.read('projects/p/heard.txt')))
    .toContain('The person answers you:\\nYes, drop it.')
  await expect
    .poll(() => loggedStep(disk))
    .toMatchObject({
      question: 'Drop the old table?',
      answer: 'Yes, drop it.',
    })
})

test('the inbox opens from a button in the top bar, right of the profile, and not from the sidebar', async ({ app, screen }) => {
  await app.open('/')
  const button = screen.getByRole('button', 'Inbox')
  await expect(button).toHaveCount(1)
  await expect(button).toBeVisible()

  const inbox = await button.boundingBox()
  const profile = await screen.getByRole('group', 'Profile').boundingBox()
  expect(inbox!.x).toBeGreaterThanOrEqual(profile!.x + profile!.width)
  expect(inbox!.x - (profile!.x + profile!.width)).toBeLessThanOrEqual(8)
  expect(Math.abs(inbox!.y - profile!.y)).toBeLessThanOrEqual(1)

  await button.tap()
  await expect(screen.getByRole('tabpanel', 'Inbox')).toBeVisible()
})
