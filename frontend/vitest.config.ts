import { defineConfig } from 'vitest/config'

export default defineConfig({
  test: {
    name: '@brood/frontend',
    include: ['tests/**/*.test.{ts,tsx}'],
  },
})
