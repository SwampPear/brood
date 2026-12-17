import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  resolve: {
    alias: [{ find: /^@\/(.*)$/, replacement: fileURLToPath(new URL('./src/$1', import.meta.url)) }],
  },
  test: {
    name: '@brood/frontend',
    include: ['tests/**/*.test.{ts,tsx}'],
    passWithNoTests: true,
  },
})
