// An agent's file as its form shows it: flat `key: value` lines between two lines of `---`, then its instructions. A change rewrites only what it changes, so lines the form does not show are kept.

const FRONTMATTER = /^---[ \t\r]*\n((?:[^\n]*\n)*?)---[ \t\r]*(?:\n|$)/

type Key = 'terminalAgent' | 'model'

const lineOf = (key: Key) => new RegExp(`^${key}[ \\t]*:(.*)(?:\\n|$)`, 'm')

function split(text: string): { keys: string; body: string } {
  const found = FRONTMATTER.exec(text)
  return found ? { keys: found[1], body: text.slice(found[0].length) } : { keys: '', body: text }
}

const valueOf = (keys: string, key: Key) => (lineOf(key).exec(keys)?.[1] ?? '').trim().replace(/^(["'])(.*)\1$/, '$2')

function withKey(keys: string, key: Key, value: string): string {
  const line = value === '' ? '' : `${key}: ${value}\n`
  return lineOf(key).test(keys) ? keys.replace(lineOf(key), () => line) : keys + line
}

const withKeys = (text: string, keys: string) => `---\n${keys}---\n${FRONTMATTER.test(text) ? '' : '\n'}${split(text).body}`

export const NEW_AGENT_TEXT = '---\nterminalAgent: claude\n---\n'

// The blank line before the instructions and the newline after them are the file's, not theirs.
export function readAgentText(text: string) {
  const { keys, body } = split(text)
  return {
    terminalAgent: valueOf(keys, 'terminalAgent'),
    model: valueOf(keys, 'model'),
    instructions: (body === text ? body : body.replace(/^\r?\n/, '')).replace(/\r?\n$/, ''),
  }
}

// A model belongs to its terminal agent, so it goes with the one it was chosen for.
export const withTerminalAgent = (text: string, terminalAgent: string) =>
  withKeys(text, withKey(withKey(split(text).keys, 'terminalAgent', terminalAgent), 'model', ''))

export const withModel = (text: string, model: string) => withKeys(text, withKey(split(text).keys, 'model', model))

export function withInstructions(text: string, instructions: string): string {
  const { body } = split(text)
  const head = text.slice(0, text.length - body.length)
  return head === '' ? `${instructions}\n` : `${head.endsWith('\n') ? head : `${head}\n`}\n${instructions}\n`
}
