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
const daemon = spawn(join(folder, 'bin', 'brood-daemon'), [], {
  env: { ...process.env, BROOD_PORT: String(port), BROOD_SITE_DIR: join(folder, 'site'), BROOD_EXTENSIONS_DIR: join(folder, 'extensions'), BROOD_USER_DATA_DIR: mkdtempSync(join(tmpdir(), 'brood-smoke-')) },
  stdio: ['ignore', 'ignore', 'inherit'],
})

// Asks to resume a session there is none of, so the socket opens without starting a shell.
function opensTerminalSocket(origin) {
  return new Promise((resolve) => {
    const upgrade = request({
      host: '127.0.0.1',
      port,
      path: '/api/terminals/socket?session=smoke&project=none&resume_only=true',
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
  await check("brood's own charts extension is served", get('/extensions/charts/index.html').then((response) => response.ok))
  await check('the api answers beside the site', get('/api/health').then((response) => response.ok))
  await check('the api refuses another origin', fetch(`http://127.0.0.1:${port}/api/config`, { headers: { Origin: 'http://elsewhere.test' } }).then((response) => response.status === 403))
  await check('the terminal socket opens from the site on 127.0.0.1', opensTerminalSocket(`http://127.0.0.1:${port}`))
  await check('the terminal socket opens from the site on localhost', opensTerminalSocket(`http://localhost:${port}`))
  await check('the terminal socket refuses another origin', opensTerminalSocket('http://elsewhere.test').then((opened) => !opened))
} finally {
  daemon.kill('SIGTERM')
}
