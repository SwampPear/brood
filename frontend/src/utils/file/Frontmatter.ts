// The lines a markdown file can open with, between two lines of `---`. A change rewrites only the key it changes, so every other line is kept.

const FRONTMATTER = /^---[ \t\r]*\n((?:[^\n]*\n)*?)---[ \t\r]*(?:\n|$)/

const lineOf = (key: string) => new RegExp(`^${key}[ \\t]*:(.*)(?:\\n|$)`, 'm')

export function splitFrontmatter(text: string): { keys: string; body: string } {
  const found = FRONTMATTER.exec(text)
  return found ? { keys: found[1], body: text.slice(found[0].length) } : { keys: '', body: text }
}

export const valueOf = (keys: string, key: string) => (lineOf(key).exec(keys)?.[1] ?? '').trim().replace(/^(["'])(.*)\1$/, '$2')

export function withKey(keys: string, key: string, value: string): string {
  const line = value === '' ? '' : `${key}: ${value}\n`
  return lineOf(key).test(keys) ? keys.replace(lineOf(key), () => line) : keys + line
}

export const withKeys = (text: string, keys: string) => `---\n${keys}---\n${FRONTMATTER.test(text) ? '' : '\n'}${splitFrontmatter(text).body}`
