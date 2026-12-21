import { mkdir, writeFile } from 'node:fs/promises'
import { createServer } from 'node:http'
import type { AddressInfo } from 'node:net'
import { join } from 'node:path'
import { expect } from 'e2e'
import { test } from '../fixtures/brood.ts'
import { type Fixtures, row, seedProfiles, seedProject } from '../fixtures/helpers.ts'

interface HeardCall {
  path?: string
  authorization?: string
  body: { questions?: Record<string, { type: string }>; response_format?: { type: string } }
}

const DECIDED = { answers: { found: { type: 'noul', noul: 0.97 }, target: { type: 'choice', choice: 'hole2', probabilities: { hole2: 0.91 } } } }
const GENERATED = { choices: [{ finish_reason: 'stop', message: { role: 'assistant', content: '{"holes": 4}' } }] }

const PAGE = `<!doctype html>
<button>Ask</button>
<button>Write</button>
<p role="status"></p>
<script type="module">
  import { brood } from '/extensions.js'
  const status = document.querySelector('p')
  const [ask, write] = document.querySelectorAll('button')
  const show = (promise, text) => promise.then(text, (error) => error.message).then((said) => (status.textContent = said))
  ask.onclick = () =>
    show(
      brood.decide({
        state: [{ id: 'hole2' }, { id: 'slot' }],
        questions: {
          found: { type: 'boolean', instructions: 'Is the big hole there?' },
          target: { type: 'choice', instructions: 'Which is it?', criteria: { hole2: 'round', slot: 'long' } },
        },
      }),
      ({ answers }) => answers.target.choice + ' ' + answers.found.probability,
    )
  write.onclick = () =>
    show(brood.generate({ instructions: 'Four holes.', state: [], schema: { type: 'object' } }), ({ value }) => 'holes ' + value.holes)
</script>
`

// A local server plays both models, laid out as OpenRouter is, so the suite sends nothing outward and needs no key.
let heard: HeardCall[] = []
const host = createServer((request, response) => {
  let body = ''
  request.on('data', (chunk) => (body += chunk))
  request.on('end', () => {
    heard.push({ path: request.url, authorization: request.headers.authorization, body: JSON.parse(body) })
    response.end(JSON.stringify(request.url?.endsWith('/decisions') ? DECIDED : GENERATED))
  })
})

test.beforeAll(async () => {
  await new Promise<void>((resolve) => host.listen(0, '127.0.0.1', resolve))
})

test.afterAll(() => {
  host.close()
})

async function openAsker(
  { app, screen, browser, daemon, sandbox }: Pick<Fixtures, 'app' | 'screen' | 'browser' | 'daemon' | 'sandbox'>,
  keys: Record<string, string>,
) {
  heard = []
  const asker = join(sandbox.extensionsDir, 'asker')
  await mkdir(asker)
  await writeFile(join(asker, 'brood.json'), JSON.stringify({ name: 'asker', files: [{ extensions: ['ask'], entry: 'index.html' }], settings: [] }))
  await writeFile(join(asker, 'index.html'), PAGE)
  const custom = { host: 'custom', model: 'any' }
  const customBaseUrl = `http://127.0.0.1:${(host.address() as AddressInfo).port}`
  await writeFile(join(sandbox.userDataDir, 'models.json'), JSON.stringify({ keys, customBaseUrl, decision: custom, reasoning: custom }))
  await seedProfiles({ daemon, sandbox })
  await seedProject({ daemon, sandbox }, 'handbook', { 'part.ask': 'x' })
  await app.open('/')
  await row(screen, 'part.ask').click()
  return browser.frameLocator('iframe')
}

test('an extension asks both models with the key brood keeps', async ({ app, screen, browser, daemon, sandbox }) => {
  const page = await openAsker({ app, screen, browser, daemon, sandbox }, { custom: 'sk-e2e' })
  await page.getByRole('button', 'Ask').click()
  await expect(page.getByRole('status')).toHaveText('hole2 0.97')
  await page.getByRole('button', 'Write').click()
  await expect(page.getByRole('status')).toHaveText('holes 4')
  expect(heard.map((call) => call.path)).toEqual(['/decisions', '/chat/completions'])
  expect(heard.every((call) => call.authorization === 'Bearer sk-e2e')).toBe(true)
  expect(heard[0].body.questions?.found.type).toBe('noul')
  expect(heard[1].body.response_format?.type).toBe('json_schema')
})

test('with no key each call fails, saying where to set one, and nothing is sent', async ({ app, screen, browser, daemon, sandbox }) => {
  const page = await openAsker({ app, screen, browser, daemon, sandbox }, {})
  await page.getByRole('button', 'Ask').click()
  await expect(page.getByRole('status')).toHaveText(
    'The decision model needs a key for the Other host, which is set in Profile Settings, under Models.',
  )
  await page.getByRole('button', 'Write').click()
  await expect(page.getByRole('status')).toHaveText(
    'The reasoning model needs a key for the Other host, which is set in Profile Settings, under Models.',
  )
  expect(heard).toEqual([])
})
