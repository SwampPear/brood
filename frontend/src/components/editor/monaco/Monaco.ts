import type * as Monaco from 'monaco-editor'

export type MonacoApi = typeof Monaco

let loading: Promise<MonacoApi> | null = null

// The editor without its worker-backed language services: highlighting comes from Shiki's grammars, and basic-languages adds only the registry that maps a file to its language.
export function loadMonaco(): Promise<MonacoApi> {
  loading ??= (async () => {
    const monaco = (await import('monaco-editor/editor/editor.api')) as unknown as MonacoApi
    await import('monaco-editor/basic-languages/monaco.contribution')
    installWorkerEnvironment()
    return monaco
  })()
  return loading
}

// Bundled rather than fetched from a CDN, so the editor works offline.
function installWorkerEnvironment() {
  if (globalThis.MonacoEnvironment) return
  globalThis.MonacoEnvironment = {
    getWorker: () => new Worker(new URL('monaco-editor/editor/editor.worker', import.meta.url), { type: 'module' }),
  }
}
