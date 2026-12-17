import { splitFrontmatter as split, valueOf, withKey, withKeys } from '@/utils/file/Frontmatter'

export const DECISION = 'decision' // What an agent's `type` is when the decision model answers it.

// An agent's file as its form shows it: flat `key: value` lines between two lines of `---`, then its instructions. A change rewrites only what it changes, so lines the form does not show are kept.

// The blank line before the instructions and the newline after them are the file's, not theirs.
export function readAgentText(text: string) {
  const { keys, body } = split(text)
  return {
    isDecision: valueOf(keys, 'type') === DECISION,
    terminalAgent: valueOf(keys, 'terminalAgent'),
    model: valueOf(keys, 'model'),
    instructions: (body === text ? body : body.replace(/^\r?\n/, '')).replace(/\r?\n$/, ''),
  }
}

// A terminal agent and a decision each stand in place of the other, and a model belongs to the terminal agent it was chosen for.
function withRunner(text: string, runner: { terminalAgent: string; type: string }): string {
  const changes = Object.entries({ ...runner, model: '' })
  return withKeys(
    text,
    changes.reduce((keys, [key, value]) => withKey(keys, key, value), split(text).keys),
  )
}

export const withTerminalAgent = (text: string, terminalAgent: string) => withRunner(text, { terminalAgent, type: '' })

export const asDecision = (text: string) => withRunner(text, { terminalAgent: '', type: DECISION })

export const withModel = (text: string, model: string) => withKeys(text, withKey(split(text).keys, 'model', model))

export function withInstructions(text: string, instructions: string): string {
  const { body } = split(text)
  const head = text.slice(0, text.length - body.length)
  return head === '' ? `${instructions}\n` : `${head.endsWith('\n') ? head : `${head}\n`}\n${instructions}\n`
}
