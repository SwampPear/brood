import { spawn } from 'node:child_process'
import { mkdtempSync } from 'node:fs'
import { request } from 'node:http'
import { createServer } from 'node:net'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const folder = join(dirname(fileURLToPath(import.meta.url)), 'dist', `brood-${process.platform}-${process.arch}`)

const port = await new Promise((resolve) => {
  const probe = createServer().listen(0, '127.0.0.1', () => {
    const { port } = probe.address()
    probe.close(() => resolve(port))
  })
})
const backend = spawn(join(folder, 'bin', 'brood-backend'), [], {
  env: { ...process.env, BROOD_PORT: String(port), BROOD_SITE_DIR: join(folder, 'site'), BROOD_BUILTIN_EXTENSIONS_DIR: join(folder, 'extensions'), BROOD_USER_DATA_DIR: mkdtempSync(join(tmpdir(), 'brood-smoke-')) },
  stdio: ['ignore', 'ignore', 'inherit'],
})

function opensEventsSocket(origin) {
  return new Promise((resolve) => {
    const upgrade = request({
      host: '127.0.0.1',
      port,
      path: '/api/events',
      headers: { Connection: 'Upgrade', Upgrade: 'websocket', 'Sec-WebSocket-Version': '13', 'Sec-WebSocket-Key': 'dGhlIHNhbXBsZSBub25jZQ==', Origin: origin },
    })
    upgrade.on('upgrade', (_, socket) => {
      socket.destroy()
      resolve(true)
    })
    upgrade.on('response', () => resolve(false))
    upgrade.on('error', () => resolve(false))
    upgrade.end()
  })
}

async function check(description, passed) {
  if (!(await passed)) throw new Error(`smoke test failed: ${description}`)
  console.log(`ok: ${description}`)
}

try {
  for (let attempt = 0; attempt < 40; attempt++) {
    if (await fetch(`http://127.0.0.1:${port}/api/health`).then((response) => response.ok, () => false)) break
    await new Promise((resolve) => setTimeout(resolve, 250))
  }
  const get = (path) => fetch(`http://127.0.0.1:${port}${path}`)
  await check('the home page is served', get('/').then(async (response) => response.ok && (await response.text()).includes('<title>brood')))
  await check('the settings page is served', get('/settings?section=general').then((response) => response.ok))
  await check("brood's own notebook extension is served", get('/extensions/builtin/jupyter/index.html').then((response) => response.ok))
  await check("brood's own charts extension is served", get('/extensions/builtin/charts/index.html').then((response) => response.ok))
  await check('the api answers beside the site', get('/api/health').then((response) => response.ok))
  await check('the events socket opens from the site on 127.0.0.1', opensEventsSocket(`http://127.0.0.1:${port}`))
  await check('the events socket opens from the site on localhost', opensEventsSocket(`http://localhost:${port}`))
  await check('the events socket refuses another origin', opensEventsSocket('http://elsewhere.test').then((opened) => !opened))
} finally {
  backend.kill('SIGTERM')
}
