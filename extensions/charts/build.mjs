import { cpSync, mkdirSync, rmSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'esbuild'

const source = dirname(fileURLToPath(import.meta.url))
// brood reads an extension from a folder of its own name, so the built one is extensions/dist/charts.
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
  define: { 'process.env.NODE_ENV': '"production"' },
})
