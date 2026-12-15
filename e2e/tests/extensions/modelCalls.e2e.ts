import { mkdir, writeFile } from 'node:fs/promises'
import { createServer, type IncomingMessage } from 'node:http'
import type { AddressInfo } from 'node:net'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test as base } from '../../fixtures/brood.ts'
import type { Fixtures } from '../../fixtures/helpers.ts'

interface HeardCall {
  path: string | undefined
  authorization: string | undefined
  body: { model: string; questions?: Record<string, { type: string }>; response_format?: { type: string } }
}

interface Host {
  baseUrl: string
  heard: HeardCall[]
}

const DECIDED = {
  answers: { found: { type: 'noul', noul: 0.97 }, target: { type: 'choice', choice: 'hole2', probabilities: { hole2: 0.91, slot: 0.09 } } },
}

const GENERATED = { choices: [{ finish_reason: 'stop', message: { role: 'assistant', content: '{"holes": 4}' } }] }

const bodyOf = async (request: IncomingMessage) => {
  let text = ''
  for await (const chunk of request) text += chunk
  return JSON.parse(text)
}

// A local server plays both models, laid out as OpenRouter is, so the suite sends nothing outward and needs no key.
const test = base.extend<{ host: Host }>({
  host: async ({}, use) => {
    const heard: HeardCall[] = []
    const server = createServer(async (request, response) => {
      heard.push({ path: request.url, authorization: request.headers.authorization, body: await bodyOf(request) })
      response.writeHead(200, { 'content-type': 'application/json' })
      response.end(JSON.stringify(request.url?.endsWith('/decisions') ? DECIDED : GENERATED))
    })
    await new Promise<void>((listening) => server.listen(0, '127.0.0.1', listening))
    await use({ baseUrl: `http://127.0.0.1:${(server.address() as AddressInfo).port}/api/v1`, heard })
    await new Promise((closed) => server.close(closed))
  },
})

const projectDirOf = (sandbox: Fixtures['sandbox']) => join(sandbox.projectsDir, 'p')

const askerManifest = JSON.stringify({
  name: 'asker',
  title: 'Asker',
  permissions: ['decide', 'generate'],
  views: [{ id: 'main', title: 'Asker', icon: 'file', entry: 'index.html', serves: 'project' }],
})

const askerPage = `<!doctype html>
<button>Ask</button>
<button>Write</button>
<p role="status"></p>
<script type="module">
  import { brood } from '/extensions.js'
  const status = document.querySelector('p')
  const [ask, write] = document.querySelectorAll('button')
  const show = (promise, text) => promise.then(text, (error) => (status.textContent = error.message))
  ask.addEventListener('click', () =>
    show(
      brood.decide({
        state: [{ id: 'hole2', shape: 'cylinder' }, { id: 'slot', shape: 'box' }],
        questions: {
          found: { type: 'boolean', instructions: 'Does the drawing hold the big hole?' },
          target: { type: 'choice', instructions: 'Which is the big hole?', criteria: { hole2: 'cylinder', slot: 'box' } },
        },
      }),
      ({ answers }) => (status.textContent = answers.target.choice + ' ' + answers.found.probability),
    ),
  )
  write.addEventListener('click', () =>
    show(
      brood.generate({ instructions: 'Four holes.', state: [], schema: { type: 'object', properties: { holes: { type: 'integer' } }, required: ['holes'] } }),
      ({ value }) => (status.textContent = 'holes ' + value.holes),
    ),
  )
</script>
`

test.beforeEach(async ({ api, sandbox }) => {
  await api.createProfile()
  await api.createProject('p')
  const asker = join(projectDirOf(sandbox), 'extensions', 'asker')
  await mkdir(asker, { recursive: true })
  await writeFile(join(asker, 'brood.json'), askerManifest)
  await writeFile(join(asker, 'index.html'), askerPage)
})

async function pointBothModelsAt(api: Fixtures['api'], host: Host) {
  await api.request('PUT', '/api/models/settings', {
    decision: { host: 'custom', model: 'typesafe/jev-1.14' },
    reasoning: { host: 'custom', model: 'anthropic/claude-sonnet-5.5' },
    keys: { custom: 'sk-e2e' },
    customBaseUrl: host.baseUrl,
  })
}

async function openAskerAllowed(app: Fixtures['app'], screen: Fixtures['screen'], browser: Fixtures['browser']) {
  await app.open('/')
  await screen.getByRole('button', 'New tab').click()
  await screen.getByRole('menuitem', 'Asker').click()
  const permissions = screen.getByRole('region', 'Allow Asker').getByRole('list', 'Permissions')
  await expect(permissions).toContainText('Send what it chooses to a decision model, through the key you set in brood, at your cost.')
  await expect(permissions).toContainText(
    'Send what it chooses to a reasoning model, which writes an answer, through the key you set in brood, at your cost.',
  )
  await screen.getByRole('button', 'Allow').click()
  return browser.frameLocator('iframe[title="Asker"]')
}

test('an extension with the decide grant asks the decision model through the key brood keeps', async ({ app, screen, browser, api, host }) => {
  await pointBothModelsAt(api, host)
  const page = await openAskerAllowed(app, screen, browser)

  await page.getByRole('button', 'Ask').click()
  await expect(page.getByRole('status')).toHaveText('hole2 0.97')
  expect(host.heard).toHaveLength(1)
  expect(host.heard[0].path).toBe('/api/v1/decisions')
  expect(host.heard[0].authorization).toBe('Bearer sk-e2e')
  expect(host.heard[0].body.questions?.found.type).toBe('noul')
})

test('an extension with the generate grant has the reasoning model write JSON in its schema', async ({ app, screen, browser, api, host }) => {
  await pointBothModelsAt(api, host)
  const page = await openAskerAllowed(app, screen, browser)

  await page.getByRole('button', 'Write').click()
  await expect(page.getByRole('status')).toHaveText('holes 4')
  expect(host.heard).toHaveLength(1)
  expect(host.heard[0].path).toBe('/api/v1/chat/completions')
  expect(host.heard[0].body.model).toBe('anthropic/claude-sonnet-5.5')
  expect(host.heard[0].body.response_format?.type).toBe('json_schema')
})

test('with no key set each call fails, saying where to set one, and nothing is sent', async ({ app, screen, browser, host }) => {
  const page = await openAskerAllowed(app, screen, browser)

  await page.getByRole('button', 'Ask').click()
  await expect(page.getByRole('status')).toHaveText('brood.decide needs a key for OpenRouter, which is set in Settings, under Models.')
  await page.getByRole('button', 'Write').click()
  await expect(page.getByRole('status')).toHaveText('brood.generate needs a key for OpenRouter, which is set in Settings, under Models.')
  expect(host.heard).toHaveLength(0)
})
