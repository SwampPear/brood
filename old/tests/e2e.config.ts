import { defineConfig } from 'e2e'
import { web } from '@e2e-dev/web'

const webPort = process.env.BROOD_E2E_WEB_PORT
if (!webPort) throw new Error('BROOD_E2E_WEB_PORT is not set: run the suite through its Makefile')

export default defineConfig({
  workers: 1,
  tests: ['**/*.e2e.ts', '!node_modules/**'],
  targets: [
    {
      name: 'web',
      engine: web(),
      app: {
        url: `http://127.0.0.1:${webPort}`,
        command: {
          executable: 'npm',
          args: ['run', '--silent', 'start'],
          cwd: '../frontend',
          env: { PORT: '{port}' },
          log: '.e2e/logs/frontend.log',
        },
      },
    },
  ],
})
