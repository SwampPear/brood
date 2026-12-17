import { fileURLToPath } from 'node:url'
import { defineConfig } from 'vitest/config'

export default defineConfig({
  resolve: {
    alias: [
      { find: /^@\/(.*)$/, replacement: fileURLToPath(new URL('./src/$1', import.meta.url)) },
      { find: /^@canvas\/(.*)$/, replacement: fileURLToPath(new URL('../../frontend/src/canvas/$1', import.meta.url)) },
    ],
  },
  test: {
    name: '@brood/extension-charts',
    include: ['tests/**/*.test.{ts,tsx}'],
  },
})
