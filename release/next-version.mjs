const [current, message = ''] = process.argv.slice(2)
const parts = /^(\d+)\.(\d+)\.(\d+)$/.exec(current ?? '')
if (!parts) {
  console.error('usage: node release/next-version.mjs <major.minor.patch> [commit message]')
  process.exit(1)
}
const [major, minor, patch] = parts.slice(1).map(Number)
if (message.includes('release:major')) console.log(`${major + 1}.0.0`)
else if (message.includes('release:minor')) console.log(`${major}.${minor + 1}.0`)
else console.log(`${major}.${minor}.${patch + 1}`)
