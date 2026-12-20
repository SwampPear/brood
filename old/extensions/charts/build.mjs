import { cpSync, mkdirSync, rmSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'esbuild'

const source = dirname(fileURLToPath(import.meta.url))
// The daemon serves each extension from a folder of its own name.
const built = join(source, '..', 'dist', 'charts')

rmSync(built, { recursive: true, force: true })
mkdirSync(built, { recursive: true })
for (const file of ['brood.json', 'index.html']) cpSync(join(source, file), join(built, file))

await build({
  absWorkingDir: source,
  bundle: true,
  minify: true,
  outdir: built,
  logLevel: 'warning',
  entryPoints: ['src/main.tsx'],
  format: 'esm',
  target: 'es2023',
  external: ['/extensions.js'],
  // The canvas it shares with the site is in the site's folder, and takes these from here, so a page has one of each.
  alias: Object.fromEntries(['react', 'react-dom', '@xyflow/react'].map((name) => [name, join(source, 'node_modules', name)])),
  define: { 'process.env.NODE_ENV': '"production"' },
})
