#!/usr/bin/env node
import { spawn } from 'node:child_process'
import { createRequire } from 'node:module'
import { createServer } from 'node:net'
import { dirname, join } from 'node:path'

const platformPackage = `@swamppear/brood-${process.platform}-${process.arch}`

function folderOfPlatformPackage() {
  try {
    return dirname(createRequire(import.meta.url).resolve(`${platformPackage}/package.json`))
  } catch {
    console.error(`brood: there is no build for ${process.platform} ${process.arch} (${platformPackage} is not installed).`)
    process.exit(1)
  }
}

function freePort() {
  return new Promise((resolve, reject) => {
    const probe = createServer()
    probe.once('error', reject)
    probe.listen(0, '127.0.0.1', () => {
      const { port } = probe.address()
      probe.close(() => resolve(port))
    })
  })
}

async function waitUntilAnswers(url) {
  for (let attempt = 0; attempt < 120; attempt++) {
    try {
      if ((await fetch(url)).ok) return true
    } catch {}
    await new Promise((resolve) => setTimeout(resolve, 250))
  }
  return false
}

const folder = folderOfPlatformPackage()
const port = await freePort()
const url = `http://127.0.0.1:${port}`
const backend = spawn(join(folder, 'bin', 'brood-backend'), [], {
  env: { ...process.env, BROOD_PORT: String(port), BROOD_SITE_DIR: join(folder, 'site'), BROOD_BUILTIN_EXTENSIONS_DIR: join(folder, 'extensions') },
  stdio: ['ignore', 'ignore', 'inherit'],
})
backend.on('exit', (code, signal) => process.exit(code ?? (signal ? 1 : 0)))
for (const signal of ['SIGINT', 'SIGTERM', 'SIGHUP']) process.on(signal, () => backend.kill('SIGTERM'))

if (!(await waitUntilAnswers(`${url}/api/health`))) {
  console.error('brood: the server did not start.')
  backend.kill('SIGTERM')
  process.exit(1)
}
console.log(`\n  brood  ${url}\n`)
if (!process.argv.includes('--no-open')) spawn('open', [url], { stdio: 'ignore' }).on('error', () => {}).unref()
