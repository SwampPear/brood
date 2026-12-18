import { createServer } from 'node:http'
import { mkdir, writeFile } from 'node:fs/promises'
import type { AddressInfo } from 'node:net'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { callTool, type Fixtures, row, seedProfiles, seedProject, waitForFile } from '../fixtures/helpers.ts'

const agent = (task: string) => `---\nterminalAgent: claude\n---\n\n${task}\n`
const ROUTER = '---\ntype: decision\n---\n\nSend each where it belongs.\n'

const SPLIT = `---
active: false
nodes:
  triage: {agent: triager}
  route: {after: [triage], agent: router}
  quick: {after: [route], agent: fixer}
  plan: {after: [route], agent: planner}
---
`

// Claude's line stands in for an agent: it writes down its task and where its tools are under the first word of its task, then waits as an agent does.
const standIn = `name=\${BROOD_TASK%%[ .]*}; printf '%s' "$BROOD_TASK" > "$name.task"; printf '%s' "$BROOD_MCP_URL" > "$name.url"; sleep 60`

// Stands in for the decision model's host: it sends a part that names a plan to the step of that name, and any other to the quick one.
const decisionModel = createServer((request, response) => {
  let body = ''
  request.on('data', (chunk) => (body += chunk))
  request.on('end', () => {
    const { state, questions } = JSON.parse(body)
    const wanted = state.part.includes('plan') ? 'plan' : state.part.includes('hand back') ? 'back' : 'quick'
    const choice = Object.keys(questions.for.criteria).find((one) => one.endsWith(`. ${wanted}`))!
    response.end(JSON.stringify({ answers: { for: { type: 'choice', choice, probabilities: { [choice]: 0.9 } } } }))
  })
})

test.beforeAll(async () => {
  await new Promise<void>((resolve) => decisionModel.listen(0, '127.0.0.1', resolve))
})

test.afterAll(() => {
  decisionModel.close()
})

// A decision whose run goes on to the automation's output, run as a step of another.
const ROUTED = `---
nodes:
  in: {trigger: input}
  route: {after: [in], agent: router}
  quick: {after: [route], agent: fixer}
  back: {after: [route], output: true}
---
`

const NESTED = `---
active: false
nodes:
  go: {trigger: manual}
  triage: {after: [go], agent: triager}
  nest: {after: [triage], automation: routed}
  plan: {after: [nest], agent: planner}
---
`

async function openSplit({ app, screen, daemon, sandbox }: Pick<Fixtures, 'app' | 'screen' | 'daemon' | 'sandbox'>, key = 'sk-e2e') {
  const custom = { host: 'custom', model: 'jev' }
  const { port } = decisionModel.address() as AddressInfo
  await mkdir(sandbox.userDataDir, { recursive: true })
  await writeFile(
    join(sandbox.userDataDir, 'models.json'),
    JSON.stringify({ keys: key ? { custom: key } : {}, customBaseUrl: `http://127.0.0.1:${port}`, decision: custom, reasoning: custom }),
  )
  await seedProfiles({ daemon, sandbox }, [{ name: 'Personal', color: '#818cf8', terminalAgentCommands: { claude: standIn } }])
  await seedProject({ daemon, sandbox }, 'handbook', {
    'agents/triager.md': agent('Triage it.'),
    'agents/fixer.md': agent('Fix it.'),
    'agents/planner.md': agent('Plan it.'),
    'agents/router.md': ROUTER,
    'automations/split.md': SPLIT,
    'automations/routed.md': ROUTED,
    'automations/nested.md': NESTED,
  })
  await app.open('/')
  await row(screen, 'split').click()
  return screen.getByRole('region', 'Automation split')
}

test('a run goes on only to the step its decision chose, told its part, and shows what was chosen', async ({
  app,
  screen,
  daemon,
  sandbox,
  disk,
}) => {
  const page = await openSplit({ app, screen, daemon, sandbox })
  await page.getByRole('button', 'Run').click()
  await callTool(await waitForFile(disk, 'projects/handbook/Triage.url'), 'hand_off', { note: 'Fix a typo.' })
  expect(await waitForFile(disk, 'projects/handbook/Fix.task')).toContain('### What triage handed off\n\nFix a typo.')
  await expect(page.getByRole('group', 'route node, ended')).toBeVisible()
  await expect(page.getByRole('group', 'plan node, not chosen')).toBeVisible()
  await page.getByRole('button', 'Terminal Agents').click()
  await page.getByRole('region', 'Terminal Agents').getByRole('tab', 'route').click()
  await expect(page.getByRole('region', 'Terminal Agents').getByRole('group', 'Chose quick')).toContainText('From triage: Fix a typo.')
  await callTool(await waitForFile(disk, 'projects/handbook/Fix.url'), 'hand_off', { note: 'Fixed.' })
  await expect(page.getByText(/^ended, started/)).toBeVisible()
  expect(await disk.exists('projects/handbook/Plan.task')).toBe(false)
})

test('a note of two parts is split between two steps', async ({ app, screen, daemon, sandbox, disk }) => {
  const page = await openSplit({ app, screen, daemon, sandbox })
  await page.getByRole('button', 'Run').click()
  await callTool(await waitForFile(disk, 'projects/handbook/Triage.url'), 'hand_off', { note: 'Fix a typo.\n\nRework it, which needs a plan.' })
  expect(await waitForFile(disk, 'projects/handbook/Fix.task')).not.toContain('Rework it')
  const planned = await waitForFile(disk, 'projects/handbook/Plan.task')
  expect(planned).toContain('Rework it, which needs a plan.')
  expect(planned).not.toContain('a typo')
})

test('a decision with no key fails, saying where to set one', async ({ app, screen, daemon, sandbox, disk }) => {
  const page = await openSplit({ app, screen, daemon, sandbox }, '')
  await page.getByRole('button', 'Run').click()
  await callTool(await waitForFile(disk, 'projects/handbook/Triage.url'), 'hand_off', { note: 'Fix a typo.' })
  await expect(page.getByRole('group', 'quick node, skipped')).toBeVisible()
  await page.getByRole('button', 'Terminal Agents').click()
  await page.getByRole('region', 'Terminal Agents').getByRole('tab', 'route').click()
  await expect(page.getByRole('region', 'Terminal Agents').getByRole('alert')).toContainText('which is set in Profile Settings, under Models.')
})

test('an agent is made a decision on its page, and a step that runs one can go on to several', async ({ app, screen, daemon, sandbox, disk }) => {
  const page = await openSplit({ app, screen, daemon, sandbox })
  await row(screen, 'router').click()
  const router = screen.getByRole('region', 'Agent router')
  await expect(router.getByRole('button', 'Run')).toHaveCount(0)
  await router.getByRole('button', 'Terminal Agent').click()
  await screen.getByRole('menuitemradio', 'Claude Code').click()
  await expect.poll(() => disk.read('projects/handbook/agents/router.md')).toBe(agent('Send each where it belongs.'))
  await expect(router.getByRole('button', 'Run')).toBeEnabled()

  await row(screen, 'split').click()
  await expect(page.getByRole('alert')).toContainText('"route" is followed by "quick" and "plan": only a step that runs a decision')
  await row(screen, 'router').click()
  await router.getByRole('button', 'Terminal Agent').click()
  await screen.getByRole('menuitemradio', 'Decision Model').click()
  await expect.poll(() => disk.read('projects/handbook/agents/router.md')).toBe(ROUTER)
  await row(screen, 'split').click()
  await expect(page.getByRole('alert')).toHaveCount(0)
  await expect(page.getByRole('button', 'Run')).toBeEnabled()
})

test('a decision can go on to the output, which hands its part back to the automation that ran it', async ({ app, screen, daemon, sandbox, disk }) => {
  await openSplit({ app, screen, daemon, sandbox })
  await row(screen, 'routed').click()
  const routed = screen.getByRole('region', 'Automation routed')
  await expect(routed.getByRole('alert')).toHaveCount(0)
  await row(screen, 'nested').click()
  const page = screen.getByRole('region', 'Automation nested')
  await page.getByRole('button', 'Run').click()
  await callTool(await waitForFile(disk, 'projects/handbook/Triage.url'), 'hand_off', { note: 'Nothing to fix, hand back.' })
  expect(await waitForFile(disk, 'projects/handbook/Plan.task')).toContain('Nothing to fix, hand back.')
  expect(await disk.exists('projects/handbook/Fix.task')).toBe(false)
})
