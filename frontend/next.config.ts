import type { NextConfig } from 'next'

const config: NextConfig = {
  devIndicators: false,
  // Next writes AGENTS.md/CLAUDE.md into the app root otherwise.
  agentRules: false,
}

export default config
