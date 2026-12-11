import type { NextConfig } from 'next'

const config: NextConfig = {
  devIndicators: false,
  // Next writes AGENTS.md/CLAUDE.md into the app root otherwise.
  agentRules: false,
  output: process.env.BROOD_STATIC_EXPORT ? 'export' : undefined,
}

export default config
