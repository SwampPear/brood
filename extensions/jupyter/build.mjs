import { cpSync, mkdirSync, rmSync, watchFile } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath } from 'node:url'
import { build, context } from 'esbuild'

const source = dirname(fileURLToPath(import.meta.url))
// brood reads an extension from a folder of its own name, so the built one is extensions/dist/jupyter.
const built = join(source, '..', 'dist', 'jupyter')

// With --watch, make dev rebuilds on every change, and brood reloads the pages showing it. The folder is kept, since brood is already serving it.
const watching = process.argv.includes('--watch')
const pages = ['brood.json', 'index.html']
const copy = (file) => cpSync(join(source, file), join(built, file))
const bundle = async (options) => (watching ? (await context(options)).watch() : build(options))

if (!watching) rmSync(built, { recursive: true, force: true })
mkdirSync(built, { recursive: true })
for (const file of pages) {
  copy(file)
  // Polled rather than watched, since an editor that saves by renaming would end a watch after its first save.
  if (watching) watchFile(join(source, file), { interval: 300 }, () => copy(file))
}

const common = { absWorkingDir: source, bundle: true, minify: true, outdir: built, logLevel: 'warning' }

await bundle({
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
await bundle({
  ...common,
  entryPoints: { 'editor.worker': 'monaco-editor/editor/editor.worker' },
  format: 'iife',
})
