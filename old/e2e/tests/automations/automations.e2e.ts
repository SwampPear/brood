import { mkdir, rm, writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test as base } from '../../fixtures/brood.ts'

interface DecisionModel {
  baseUrl: string
  // What each call sent: the state, and each question by its name.
  heard: { state: unknown; questions: Record<string, { instructions?: string; criteria?: Record<string, string> }> }[]
}

// A local server plays the decision model, laid out as OpenRouter is, so the suite sends nothing outward and needs no key: it says whatever it is asked of is for the step named agent 3.
const test = base.extend<{ decisionModel: DecisionModel }>({
  decisionModel: async ({}, use) => {
    const heard: DecisionModel['heard'] = []
    const server = createServer(async (request, response) => {
      let text = ''
      for await (const chunk of request) text += chunk
      const body = JSON.parse(text)
      heard.push(body)
      const answers = Object.fromEntries(
        Object.entries<{ criteria: Record<string, string> }>(body.questions).map(([key, question]) => {
          const choice = Object.keys(question.criteria).find((one) => one.endsWith('. agent 3'))
          return [key, { type: 'choice', choice, probabilities: { [choice ?? '']: 0.96 } }]
        }),
      )
      response.writeHead(200, { 'content-type': 'application/json' })
      response.end(JSON.stringify({ answers }))
    })
    await new Promise<void>((listening) => server.listen(0, '127.0.0.1', listening))
    await use({ baseUrl: `http://127.0.0.1:${(server.address() as AddressInfo).port}/api/v1`, heard })
    await new Promise((closed) => server.close(closed))
  },
})

// Claude's line stands in for the agent: it appends the instructions it was handed to a file, so the test reads the order the steps ran in. Each step runs one of two saved agents, told first and second.
test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile('tester')
  await api.createProject('p')
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: `printf '%s\\n' "$BROOD_TASK" >> order.txt` },
  })
  const agents = join(sandbox.projectsDir, 'p', 'agents')
  await mkdir(agents, { recursive: true })
  for (const name of ['first', 'second']) await writeFile(join(agents, `${name}.md`), `---\nterminalAgent: claude\n---\n${name}\n`)
})

test('a two-step automation built on the page is saved as a file, and running it runs each step after the one before', async ({
  app,
  screen,
  disk,
}) => {
  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()

  const panel = screen.getByRole('tabpanel', 'Untitled')
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Manual').tap()
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await panel.getByLabel('agent 2 node').getByRole('button', 'Agent').tap()
  await screen.getByRole('menuitemradio', 'second').tap()
  await expect
    .poll(() => disk.exists('projects/p/automations/Untitled.md').then((there) => there && disk.read('projects/p/automations/Untitled.md')))
    .toBe(
      '---\nactive: false\nnodes:\n  trigger: {trigger: manual}\n  agent: {after: [trigger], agent: first}\n  agent 2: {after: [agent], agent: second}\n---\n',
    )

  await panel.getByRole('button', 'Run').tap()
  await expect.poll(() => disk.exists('projects/p/order.txt').then((there) => there && disk.read('projects/p/order.txt'))).toBe('first\nsecond\n')
  await expect(panel.getByLabel('agent 2 node, ended')).toBeVisible()
})

test('New Automation opens an Untitled automation at once, and a step can be made to come after another by dragging a link to it', async ({
  app,
  screen,
  disk,
}) => {
  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()
  await expect(screen.getByRole('tab', 'Untitled')).toHaveAttribute('aria-selected', 'true')

  const panel = screen.getByRole('tabpanel', 'Untitled')
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Manual').tap()
  await panel.getByLabel('Link from trigger').dragTo(panel.getByLabel('Link to agent'))
  await expect
    .poll(() => disk.exists('projects/p/automations/Untitled.md').then((there) => there && disk.read('projects/p/automations/Untitled.md')))
    .toContain('agent: {after: [trigger], agent: first}')
})

test('the page offers no agent step, and an empty diagram says nothing', async ({ app, screen }) => {
  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()
  const panel = screen.getByRole('tabpanel', 'Untitled')
  await panel.getByRole('button', 'Add Node').tap()
  await expect(screen.getByRole('menuitem', 'Agent')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Agent Step')).toHaveCount(0)
  await expect(panel.getByText('Add a trigger')).toHaveCount(0)
  await expect(panel.getByText('Not run yet')).toHaveCount(0)
})

test('an automation saves itself: the page has no Save button, and a change to a saved one is written to its file', async ({ app, screen, disk }) => {
  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()

  const panel = screen.getByRole('tabpanel', 'Untitled')
  await expect(panel.getByRole('button', 'Save')).toHaveCount(0)
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Manual').tap()
  await expect
    .poll(() => disk.exists('projects/p/automations/Untitled.md').then((there) => there && disk.read('projects/p/automations/Untitled.md')))
    .toBe('---\nactive: false\nnodes:\n  trigger: {trigger: manual}\n---\n')

  await panel.getByRole('switch', 'Active').tap()
  await expect.poll(() => disk.read('projects/p/automations/Untitled.md')).toBe('---\nactive: true\nnodes:\n  trigger: {trigger: manual}\n---\n')
})

test('the run button stops the run while one is going, skipping the steps after, and the trash button deletes the file once its name is typed', async ({
  app,
  screen,
  api,
  sandbox,
  disk,
}) => {
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: 'sleep 60' },
  })
  await mkdir(join(sandbox.projectsDir, 'p', 'automations'), {
    recursive: true,
  })
  await writeFile(
    join(sandbox.projectsDir, 'p', 'automations', 'nightly.md'),
    '---\nactive: false\nnodes:\n  one: {agent: first}\n  two: {after: [one], agent: second}\n---\n',
  )

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await panel.getByRole('button', 'Run').tap()
  await expect(panel.getByRole('button', 'Run')).toHaveCount(0)
  await panel.getByRole('button', 'Stop').tap()
  await expect(panel.getByRole('button', 'Stop')).toHaveCount(0)
  await expect(panel.getByRole('button', 'Run')).toBeVisible()
  const { runs } = await api.request('GET', '/api/automations')
  expect(runs[0].outcome).not.toBe('running')
  expect(runs[0].steps[1].outcome).toBe('skipped')

  await panel.getByRole('button', 'Delete Automation').tap()
  const confirm = screen.getByRole('dialog', 'Delete nightly?')
  await expect(confirm.getByRole('button', 'Delete Automation')).toBeDisabled()
  await confirm.getByLabel('Type nightly to confirm').fill('nightly')
  await confirm.getByRole('button', 'Delete Automation').tap()
  await expect.poll(() => disk.exists('projects/p/automations/nightly.md')).toBe(false)
  await expect(screen.getByRole('tabpanel', 'nightly')).toHaveCount(0)
})

test("the diagram's add button offers a schedule by its unit, edited on the node itself with its name, and removed there, each written to the file", async ({
  app,
  screen,
  disk,
}) => {
  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()

  const panel = screen.getByRole('tabpanel', 'Untitled')
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Schedule').tap()
  await screen.getByRole('menuitem', 'Hour').tap()
  const node = panel.getByLabel('trigger node')
  await expect(node.getByRole('spinbutton', 'Schedule')).toHaveValue('1')
  await node.getByRole('button', 'Increase Schedule').tap()
  await expect
    .poll(() => disk.exists('projects/p/automations/Untitled.md').then((there) => there && disk.read('projects/p/automations/Untitled.md')))
    .toContain('every: 2h')

  await expect(panel.getByRole('complementary', 'Node')).toHaveCount(0)
  await node.getByRole('textbox', 'Node name').fill('nightly')
  await node.getByRole('textbox', 'Node name').press('Enter')
  await expect.poll(() => disk.read('projects/p/automations/Untitled.md')).toContain('nightly: {trigger: {every: 2h}}')
  await panel.getByLabel('nightly node').getByRole('button', 'Remove Node').tap()
  await expect(panel.getByLabel('nightly node')).toHaveCount(0)
  await expect.poll(() => disk.read('projects/p/automations/Untitled.md')).not.toContain('every')
})

test("the Agents button shows each step's agent in a tab of its own as it works, and nothing typed there reaches it", async ({
  app,
  screen,
  browser,
  api,
  sandbox,
}) => {
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: `echo "agent on $BROOD_TASK"; sleep 2` },
  })
  await mkdir(join(sandbox.projectsDir, 'p', 'automations'), {
    recursive: true,
  })
  await writeFile(
    join(sandbox.projectsDir, 'p', 'automations', 'nightly.md'),
    '---\nactive: false\nnodes:\n  one: {agent: first}\n  two: {after: [one], agent: second}\n---\n',
  )

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await panel.getByRole('button', 'Terminal Agents').tap()
  await expect(panel.getByText('No terminal agent has started work yet.')).toBeVisible()

  await panel.getByRole('button', 'Run').tap()
  await expect(panel.getByRole('tab', 'one')).toHaveAttribute('aria-selected', 'true')
  const one = panel.getByRole('tabpanel', 'one terminal agent')
  await expect(one).toContainText('agent on first')
  await one.click()
  await browser.keyboard.type('typed-by-the-watcher')

  await expect(panel.getByRole('tab', 'two')).toHaveAttribute('aria-selected', 'true')
  await expect(panel.getByRole('tabpanel', 'two terminal agent')).toContainText('agent on second')
  await panel.getByRole('tab', 'one').tap()
  await expect(one).toContainText('this terminal agent has finished')
  await expect(one).not.toContainText('typed-by-the-watcher')
})

test('the Agents button opened after a step has ended still shows what its agent said', async ({ app, screen, api, sandbox }) => {
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: `echo "agent on $BROOD_TASK"` },
  })
  await mkdir(join(sandbox.projectsDir, 'p', 'automations'), {
    recursive: true,
  })
  await writeFile(join(sandbox.projectsDir, 'p', 'automations', 'nightly.md'), '---\nactive: false\nnodes:\n  one: {agent: first}\n---\n')

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await panel.getByRole('button', 'Run').tap()
  await expect
    .poll(async () => {
      const { runs } = await api.request('GET', '/api/automations')
      return runs[0]?.outcome
    })
    .toBe('ended')

  await panel.getByRole('button', 'Terminal Agents').tap()
  const one = panel.getByRole('tabpanel', 'one terminal agent')
  await expect(one).toContainText('agent on first')
  await expect(one).toContainText('this terminal agent has finished')
})

const TWO_NODES = '---\nactive: false\nnodes:\n  one: {agent: first}\n  two: {after: [one], agent: second}\n---\n'

async function writeAutomation(projectsDir: string, name: string, text: string) {
  await mkdir(join(projectsDir, 'p', 'automations'), { recursive: true })
  await writeFile(join(projectsDir, 'p', 'automations', `${name}.md`), text)
}

test("an automation's title is a field that renames it: a draft at once, a saved one with its file, and not onto a name taken", async ({
  app,
  screen,
  sandbox,
  disk,
}) => {
  await writeAutomation(sandbox.projectsDir, 'taken', TWO_NODES)

  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()
  await screen.getByRole('textbox', 'Automation name').fill('nightly')
  await screen.getByRole('textbox', 'Automation name').press('Enter')
  const panel = screen.getByRole('tabpanel', 'nightly')
  await expect(panel.getByRole('textbox', 'Automation name')).toHaveValue('nightly')
  expect(await disk.exists('projects/p/automations/nightly.md')).toBe(false)
  await panel.getByRole('switch', 'Active').tap()
  await expect.poll(() => disk.exists('projects/p/automations/nightly.md')).toBe(true)

  await panel.getByRole('textbox', 'Automation name').fill('taken')
  await panel.getByRole('textbox', 'Automation name').press('Enter')
  await expect(panel.getByRole('alert')).toHaveText('taken is taken.')
  await panel.getByRole('textbox', 'Automation name').fill('weekly')
  await panel.getByRole('textbox', 'Automation name').press('Enter')
  await expect.poll(() => disk.exists('projects/p/automations/weekly.md')).toBe(true)
  expect(await disk.exists('projects/p/automations/nightly.md')).toBe(false)
  await expect(screen.getByRole('tab', 'weekly')).toHaveAttribute('aria-selected', 'true')
})

test("a change made to an open automation's file elsewhere shows on the page, and a file that cannot run says why and is not run", async ({
  app,
  screen,
  sandbox,
  api,
}) => {
  await writeAutomation(sandbox.projectsDir, 'nightly', TWO_NODES)

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await expect(panel.getByLabel('two node')).toBeVisible()

  await writeAutomation(
    sandbox.projectsDir,
    'nightly',
    '---\nactive: false\nnodes:\n  one: {agent: first}\n  later: {after: [one], agent: second}\n---\n',
  )
  await expect(panel.getByLabel('later node')).toBeVisible()
  await expect(panel.getByLabel('two node')).toHaveCount(0)

  await writeAutomation(sandbox.projectsDir, 'nightly', '---\nactive: false\nnodes:\n  one: {after: [ghost], agent: first}\n---\n')
  await expect(panel.getByRole('alert')).toHaveText('"one" comes after "ghost", which is no node of this automation.')
  await panel.getByRole('button', 'Run').tap()
  await expect(panel.getByRole('alert')).toHaveCount(2)
  const { runs } = await api.request('GET', '/api/automations')
  expect(runs).toEqual([])
})

test('a node renamed on its card keeps its links, and a name another node has is not taken', async ({ app, screen, sandbox, disk }) => {
  await writeAutomation(sandbox.projectsDir, 'nightly', TWO_NODES)

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  const name = panel.getByLabel('one node').getByRole('textbox', 'Node name')
  await name.fill('two')
  await expect(name).toHaveAttribute('aria-invalid', 'true')
  await name.press('Enter')
  await expect(name).toHaveValue('one')

  await name.fill('first step')
  await name.press('Enter')
  await expect
    .poll(() => disk.read('projects/p/automations/nightly.md'))
    .toBe('---\nactive: false\nnodes:\n  first step: {agent: first}\n  two: {after: [first step], agent: second}\n---\n')
  await expect(panel.getByLabel('first step node')).toBeVisible()
})

test('a project with no agents offers no agent step to add', async ({ app, screen, sandbox }) => {
  await rm(join(sandbox.projectsDir, 'p', 'agents'), { recursive: true })

  await app.open('/')
  await screen.getByRole('button', 'Automations').secondaryTap()
  await screen.getByRole('menuitem', 'New Automation').tap()
  await screen.getByRole('tabpanel', 'Untitled').getByRole('button', 'Add Node').tap()
  await expect(screen.getByRole('menuitem', 'Manual')).toBeVisible()
  await expect(screen.getByRole('menuitem', 'Agent')).toHaveAttribute('aria-disabled', 'true')
})

test('a step whose agent hands off starts the next at once, and the Agents pane shows the note each handed on', async ({
  app,
  screen,
  api,
  sandbox,
}) => {
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: {
      claude: `curl -s "$BROOD_A2A_URL/handoff" -d "{\\"note\\": \\"done with $BROOD_TASK\\"}"; sleep 60`,
    },
  })
  await writeAutomation(sandbox.projectsDir, 'nightly', TWO_NODES)

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await panel.getByRole('button', 'Terminal Agents').tap()
  await panel.getByRole('button', 'Run').tap()

  await expect(panel.getByLabel('two handed off')).toHaveText('done with second')
  await panel.getByRole('tab', 'one').tap()
  await expect(panel.getByLabel('one handed off')).toHaveText('done with first')
  await expect(panel.getByRole('button', 'Run')).toBeVisible()
})

test('a decision is an agent made on its page with the decision model in place of a terminal agent, and a step that runs it starts only the step the decision model chose', async ({
  app,
  screen,
  api,
  sandbox,
  disk,
  decisionModel,
}) => {
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: `curl -s "$BROOD_A2A_URL/handoff" -d "{\\"note\\": \\"done with $BROOD_TASK\\"}"; sleep 60` },
  })
  await api.request('PUT', '/api/models/settings', {
    decision: { host: 'custom', model: 'typesafe/jev-1.14' },
    keys: { custom: 'sk-e2e' },
    customBaseUrl: decisionModel.baseUrl,
  })
  await writeAutomation(sandbox.projectsDir, 'nightly', '---\nactive: false\nnodes:\n  one: {agent: first}\n---\n')

  await app.open('/')
  await screen.getByRole('button', 'Agents').secondaryTap()
  await screen.getByRole('menuitem', 'New Agent').tap()
  const agent = screen.getByRole('tabpanel', 'Untitled')
  await agent.getByRole('textbox', 'Instructions').fill('Go on to whichever step the first calls for.')
  await agent.getByRole('button', 'Terminal Agent').tap()
  await screen.getByRole('menuitemradio', 'Decision Model').tap()
  await expect(agent.getByRole('button', 'Run')).toBeHidden()
  await expect
    .poll(() => disk.exists('projects/p/agents/Untitled.md').then((there) => there && disk.read('projects/p/agents/Untitled.md')))
    .toBe('---\ntype: decision\n---\n\nGo on to whichever step the first calls for.\n')

  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await panel.getByLabel('one node').tap()
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await panel.getByLabel('agent node').getByRole('button', 'Agent').tap()
  await screen.getByRole('menuitemradio', 'Untitled').tap()
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await panel.getByLabel('agent 2 node').getByRole('button', 'Agent').tap()
  await screen.getByRole('menuitemradio', 'first').tap()
  await panel.getByLabel('agent node', { exact: true }).tap()
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await panel.getByLabel('agent 3 node').getByRole('button', 'Agent').tap()
  await screen.getByRole('menuitemradio', 'second').tap()
  await expect
    .poll(() => disk.read('projects/p/automations/nightly.md'))
    .toBe(
      '---\nactive: false\nnodes:\n  one: {agent: first}\n  agent: {after: [one], agent: Untitled}\n  agent 2: {after: [agent], agent: first}\n  agent 3: {after: [agent], agent: second}\n---\n',
    )

  await panel.getByLabel('Link from one').dragTo(panel.getByLabel('Link to agent 3'))
  await expect(panel.getByText('Only a step that runs a decision agent goes on to more than one node: put one after one.')).toBeVisible()

  await panel.getByRole('button', 'Run').tap()
  await expect(panel.getByLabel('agent 2 node, not chosen')).toBeVisible()
  await expect(panel.getByLabel('agent node, ended', { exact: true })).toBeVisible()
  await expect(panel.getByLabel('agent 3 node, ended')).toBeVisible()
  const { runs } = await api.request('GET', '/api/automations')
  expect(runs[0].outcome).toBe('ended')
  expect(runs[0].steps[1].chose).toEqual(['agent 3'])
  expect(runs[0].steps[1].handed).toEqual({ 'agent 3': [{ step: 'one', note: 'done with first' }] })
  expect(decisionModel.heard).toHaveLength(1)
  expect(decisionModel.heard[0].state).toEqual({ automation: 'nightly', step: 'agent', from: 'one', part: 'done with first' })
  expect(decisionModel.heard[0].questions.for.instructions).toBe(
    'Go on to whichever step the first calls for.\n\nWhich step is this part of what the step "one" handed off for?',
  )
  expect(Object.keys(decisionModel.heard[0].questions.for.criteria ?? {}).sort()).toEqual(['1. agent 2', '2. agent 3', 'every step', 'no step'])

  await panel.getByRole('button', 'Terminal Agents').tap()
  await panel.getByRole('tab', 'agent', { exact: true }).tap()
  const decision = panel.getByRole('tabpanel', 'agent decision')
  await expect(decision.getByText('Chose agent 3')).toBeVisible()
  await expect(decision.getByText('From one: done with first')).toBeVisible()
  await panel.getByRole('tab', 'one', { exact: true }).tap()
  await expect(panel.getByRole('tabpanel', 'one terminal agent')).toBeVisible()
  await expect(decision).toBeHidden()

  await panel.getByRole('button', 'Terminal Agents').tap()
  const name = panel.getByLabel('agent node, ended', { exact: true }).getByRole('textbox', 'Node name')
  await name.fill('route')
  await name.press('Enter')
  await expect(panel.getByLabel('route node', { exact: true })).toBeVisible()
  await panel.getByRole('button', 'Terminal Agents').tap()
  await expect(panel.getByRole('tab', 'agent', { exact: true })).toBeVisible()
})

test('a decision with no key for its model fails where the page says why, and a node added after a step that has one stands apart with the reason', async ({
  app,
  screen,
  api,
  sandbox,
}) => {
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: `curl -s "$BROOD_A2A_URL/handoff" -d "{\\"note\\": \\"done with $BROOD_TASK\\"}"; sleep 60` },
  })
  await writeFile(join(sandbox.projectsDir, 'p', 'agents', 'router.md'), '---\ntype: decision\n---\n\nAlways go on.\n')
  await writeAutomation(
    sandbox.projectsDir,
    'nightly',
    '---\nactive: false\nnodes:\n  one: {agent: first}\n  route: {after: [one], agent: router}\n  two: {after: [route], agent: second}\n---\n',
  )

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await panel.getByRole('button', 'Run').tap()
  await expect(panel.getByLabel('route node, failed')).toBeVisible()
  await expect(panel.getByLabel('two node, skipped')).toBeVisible()
  await expect(panel.getByText(/^route failed: .*set in Settings/)).toBeVisible()

  await panel.getByRole('button', 'Terminal Agents').tap()
  await panel.getByRole('tab', 'route').tap()
  await expect(panel.getByRole('tabpanel', 'route decision').getByText(/set in Settings/)).toBeVisible()
  await panel.getByRole('button', 'Terminal Agents').tap()

  await panel.getByLabel('one node, ended').tap()
  await panel.getByRole('button', 'Add Node').tap()
  await screen.getByRole('menuitem', 'Agent').tap()
  await expect(
    panel.getByText('agent stands apart: one has a node after it already, and only a step that runs a decision agent goes on to more than one.'),
  ).toBeVisible()
})

test('a decision with no step after it has a tab saying it chose none', async ({ app, screen, api, sandbox }) => {
  await api.request('PUT', '/api/profiles', {
    from: 'tester',
    terminalAgentCommands: { claude: `curl -s "$BROOD_A2A_URL/handoff" -d "{\\"note\\": \\"done with $BROOD_TASK\\"}"; sleep 60` },
  })
  await writeFile(join(sandbox.projectsDir, 'p', 'agents', 'router.md'), '---\ntype: decision\n---\n\nAlways go on.\n')
  await writeAutomation(
    sandbox.projectsDir,
    'nightly',
    '---\nactive: false\nnodes:\n  one: {agent: first}\n  route: {after: [one], agent: router}\n---\n',
  )

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await panel.getByRole('button', 'Run').tap()
  await expect(panel.getByLabel('route node, ended')).toBeVisible()

  await panel.getByRole('button', 'Terminal Agents').tap()
  await panel.getByRole('tab', 'route').tap()
  await expect(panel.getByRole('tabpanel', 'route decision').getByText('It chose no step after it.')).toBeVisible()
})

test('a decision the backend stopped during has a tab saying it was interrupted', async ({ app, screen, sandbox, backend }) => {
  await writeFile(join(sandbox.projectsDir, 'p', 'agents', 'router.md'), '---\ntype: decision\n---\n\nAlways go on.\n')
  await writeAutomation(sandbox.projectsDir, 'nightly', '---\nactive: false\nnodes:\n  route: {agent: router}\n---\n')
  const startedAt = new Date().toISOString()
  const logged = join(sandbox.projectsDir, 'p', '.brood', 'automations')
  await mkdir(logged, { recursive: true })
  await writeFile(
    join(logged, 'runs.json'),
    JSON.stringify([
      {
        automation: 'nightly',
        id: 'automation-1',
        event: { kind: 'manual' },
        startedAt,
        endedAt: null,
        outcome: 'running',
        steps: [{ node: 'route', startedAt, endedAt: null, outcome: 'running' }],
      },
    ]),
  )
  await backend.restart()

  await app.open('/')
  await screen.getByRole('button', 'Automations').tap()
  await screen.getByRole('option', 'nightly').tap()
  const panel = screen.getByRole('tabpanel', 'nightly')
  await panel.getByRole('button', 'Terminal Agents').tap()
  await expect(panel.getByRole('tabpanel', 'route decision').getByText('It was interrupted before it decided.')).toBeVisible()
})
