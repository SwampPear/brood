import { spawn } from 'node:child_process'
import { mkdirSync, mkdtempSync, readFileSync, rmSync, symlinkSync } from 'node:fs'
import { request } from 'node:http'
import { tmpdir } from 'node:os'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const dist = join(dirname(fileURLToPath(import.meta.url)), 'dist')
const platformPackage = `brood-${process.platform}-${process.arch}`
const launcherFolder = join(dist, 'brood')

// Puts the platform package where npm would install it, for the launcher to find.
const scope = join(launcherFolder, 'node_modules', '@swamppear')
rmSync(scope, { recursive: true, force: true })
mkdirSync(scope, { recursive: true })
symlinkSync(join(dist, platformPackage), join(scope, platformPackage))

const { bin } = JSON.parse(readFileSync(join(launcherFolder, 'package.json'), 'utf8'))
const launcher = spawn(join(launcherFolder, bin.brood), ['--no-open'], {
  env: { ...process.env, BROOD_USER_DATA_DIR: mkdtempSync(join(tmpdir(), 'brood-smoke-')) },
  stdio: ['ignore', 'pipe', 'inherit'],
})

function printedUrl() {
  return new Promise((resolve, reject) => {
    let printed = ''
    launcher.stdout.on('data', (chunk) => {
      printed += chunk
      const [url] = printed.match(/http:\/\/127\.0\.0\.1:\d+(?=\s)/) ?? []
      if (url) resolve(url)
    })
    launcher.on('error', reject)
    launcher.on('exit', (code) => reject(new Error(`smoke test failed: the launcher exited with ${code} before it printed its address`)))
  })
}

// Asks to resume a session there is none of, so the socket opens without starting a shell.
function opensTerminalSocket(port, origin) {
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
  const url = await printedUrl()
  const { port } = new URL(url)
  const get = (path) => fetch(`${url}${path}`)
  await check('the home page is served', get('/').then(async (response) => response.ok && (await response.text()).includes('<title>brood')))
  await check("brood's own charts extension is served", get('/extensions/charts/index.html').then((response) => response.ok))
  await check('the api answers beside the site', get('/api/health').then((response) => response.ok))
  await check('the api refuses another origin', fetch(`${url}/api/config`, { headers: { Origin: 'http://elsewhere.test' } }).then((response) => response.status === 403))
  await check('the terminal socket opens from the site on 127.0.0.1', opensTerminalSocket(port, url))
  await check('the terminal socket opens from the site on localhost', opensTerminalSocket(port, `http://localhost:${port}`))
  await check('the terminal socket refuses another origin', opensTerminalSocket(port, 'http://elsewhere.test').then((opened) => !opened))
} finally {
  launcher.kill('SIGTERM')
}
