import { isMap, parseDocument } from 'yaml'
import type { AutomationNode, Trigger } from '@/types/Automation'
import { splitFrontmatter, valueOf, withKey, withKeys } from '@/utils/file/Frontmatter'

const textOf = (value: unknown) => (typeof value === 'string' ? value : '')

function triggerOf(written: unknown): Trigger | null {
  if (written === 'manual') return { kind: 'manual' }
  const { every, github } = (written ?? {}) as { every?: unknown; github?: { on?: unknown; repo?: unknown } }
  if (every !== undefined) return { kind: 'every', every: textOf(every) }
  return github ? { kind: 'github', on: textOf(github.on), repo: textOf(github.repo) } : null
}

// An automation's nodes in its file's order, or null when the file does not read as nodes and can only be shown as text.
export function readNodes(text: string): AutomationNode[] | null {
  const read = parseDocument(splitFrontmatter(text).keys)
  if (read.errors.length > 0) return null
  const nodes = read.get('nodes')
  if (nodes === undefined || nodes === null) return []
  if (!isMap(nodes)) return null
  return nodes.items.map(({ key, value }) => {
    const written = (isMap(value) ? value.toJS(read) : {}) as { after?: unknown; trigger?: unknown; agent?: unknown }
    return {
      name: String(key),
      after: Array.isArray(written.after) ? written.after.map(String) : [],
      trigger: triggerOf(written.trigger),
      agent: typeof written.agent === 'string' ? written.agent : null,
    }
  })
}

export const isActive = (text: string) => valueOf(splitFrontmatter(text).keys, 'active') === 'true'

export const withActive = (text: string, active: boolean) => withKeys(text, withKey(splitFrontmatter(text).keys, 'active', String(active)))
