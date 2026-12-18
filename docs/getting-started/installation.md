# Installation

brood is a command center for terminal agents and an automation orchestrator, wrapped in a local daemon and web app. It ships on npm as `@swamppear/brood`.

## Requirements

brood runs on Mac, on Apple silicon or Intel, with Node 18 or later and git installed. To run agents, you also need at least one authenticated terminal agent. brood opens agents in its tabs but does not install them. You can start brood first and configure terminal agents later from ***Profile Settings → Terminal Agents***.

## Install

Install the `brood` command globally with npm:

```command
npm install --global @swamppear/brood
```

## Troubleshooting

If you are using an Intel Mac or If brood says `there is no build for darwin arm64`, npm skipped the build for your Mac's chip, usually because optional dependencies are turned off in your npm config. Install it directly:

```command
npm install --global @swamppear/brood-darwin-arm64
```

## Start

Run `$ brood` in any terminal. The brood process runs as long as the terminal lives. brood automatically routes to available ports on the machine.