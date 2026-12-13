import { cpSync, mkdirSync, rmSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { build } from 'esbuild'

const source = dirname(fileURLToPath(import.meta.url))
// brood reads an extension from a folder of its own name, so the built one is extensions/dist/jupyter.
const built = join(source, '..', 'dist', 'jupyter')

rmSync(built, { recursive: true, force: true })
mkdirSync(built, { recursive: true })
for (const file of ['brood.json', 'index.html']) cpSync(join(source, file), join(built, file))

const common = { absWorkingDir: source, bundle: true, minify: true, outdir: built, logLevel: 'warning' }

await build({
  ...common,
  entryPoints: ['src/main.tsx'],
  format: 'esm',
  splitting: true,
  target: 'es2023',
  external: ['/extensions.js'],
  loader: { '.ttf': 'file' },
  define: { 'process.env.NODE_ENV': '"production"' },
})

// A classic script, since the page starts the worker from a blob, which can import nothing by address.
await build({
  ...common,
  entryPoints: { 'editor.worker': 'monaco-editor/editor/editor.worker' },
  format: 'iife',
})
