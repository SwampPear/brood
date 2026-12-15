import { execFileSync } from 'node:child_process'
import { chmodSync, cpSync, mkdirSync, rmSync, writeFileSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'

const [version] = process.argv.slice(2)
if (!/^\d+\.\d+\.\d+$/.test(version ?? '')) {
  console.error('usage: node release/build.mjs <major.minor.patch>')
  process.exit(1)
}

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const dist = join(root, 'release', 'dist')
const targets = [
  { platform: 'darwin', cpu: 'arm64', goarch: 'arm64' },
  { platform: 'darwin', cpu: 'x64', goarch: 'amd64' },
]
const common = {
  version,
  license: 'MIT',
  repository: { type: 'git', url: 'git+https://github.com/SwampPear/brood.git' },
  publishConfig: { access: 'public' },
}

function run(command, args, options) {
  execFileSync(command, args, { stdio: 'inherit', ...options })
}

function writePackage(folder, fields) {
  writeFileSync(join(folder, 'package.json'), JSON.stringify({ ...common, ...fields }, null, 2) + '\n')
  cpSync(join(root, 'LICENSE'), join(folder, 'LICENSE'))
}

rmSync(dist, { recursive: true, force: true })
run('npm', ['run', '--silent', 'build'], {
  cwd: join(root, 'frontend'),
  env: { ...process.env, BROOD_STATIC_EXPORT: '1', NEXT_PUBLIC_API_URL: '' },
})

for (const name of ['jupyter', 'charts']) run('npm', ['run', '--silent', 'build'], { cwd: join(root, 'extensions', name) })

const optionalDependencies = {}
for (const { platform, cpu, goarch } of targets) {
  const name = `@swamppear/brood-${platform}-${cpu}`
  const folder = join(dist, `brood-${platform}-${cpu}`)
  mkdirSync(join(folder, 'bin'), { recursive: true })
  run('go', ['build', '-trimpath', '-ldflags=-s -w', '-o', join(folder, 'bin', 'brood-backend'), './cmd/server'], {
    cwd: join(root, 'backend'),
    env: { ...process.env, CGO_ENABLED: '0', GOOS: platform, GOARCH: goarch },
  })
  chmodSync(join(folder, 'bin', 'brood-backend'), 0o755)
  cpSync(join(root, 'frontend', 'out'), join(folder, 'site'), { recursive: true })
  cpSync(join(root, 'extensions', 'dist'), join(folder, 'extensions'), { recursive: true })
  writePackage(folder, {
    name,
    description: `The ${platform} ${cpu} build of brood.`,
    os: [platform],
    cpu: [cpu],
    files: ['bin', 'site', 'extensions'],
  })
  optionalDependencies[name] = version
}

const launcher = join(dist, 'brood')
cpSync(join(root, 'release', 'launcher'), launcher, { recursive: true })
chmodSync(join(launcher, 'bin', 'brood.js'), 0o755)
writePackage(launcher, {
  name: '@swamppear/brood',
  description: 'A folder of markdown and the code repositories it is about, side by side, in your browser.',
  type: 'module',
  bin: { brood: 'bin/brood.js' },
  files: ['bin'],
  engines: { node: '>=18' },
  optionalDependencies,
})
console.log(`built ${version} in ${dist}`)
