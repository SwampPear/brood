import { findMath, type MathSpan } from './Math'

export interface Span {
  from: number
  to: number
}

export interface Marker extends Span {
  owner: Span
  inline?: boolean
}

export interface Styled extends Span {
  className: string
}

export interface Fence {
  open: Span
  close: Span | null
  owner: Span
}

export interface Task {
  box: Span
  state: Span
  text: Span
  done: boolean
}

export type Align = 'left' | 'center' | 'right' | null

export interface Table extends Span {
  header: string[]
  align: Align[]
  rows: string[][]
}

export interface Scan {
  markers: Marker[]
  styled: Styled[]
  blocks: MathSpan[]
  fences: Fence[]
  tasks: Task[]
  tables: Table[]
}

function cells(line: string): string[] {
  let text = line.trim()
  if (text.startsWith('|')) text = text.slice(1)
  if (text.endsWith('|') && !text.endsWith('\\|')) text = text.slice(0, -1)
  const out: string[] = []
  let cell = ''
  for (let i = 0; i < text.length; i++) {
    if (text[i] === '\\' && text[i + 1] === '|') {
      cell += '|'
      i++
      continue
    }
    if (text[i] === '|') {
      out.push(cell.trim())
      cell = ''
      continue
    }
    cell += text[i]
  }
  out.push(cell.trim())
  return out
}

const DELIMITER = /^:?-+:?$/

function alignments(line: string): Align[] | null {
  const parts = cells(line)
  if (!parts.length || !parts.every((part) => DELIMITER.test(part))) return null
  return parts.map((part) => {
    const left = part.startsWith(':')
    const right = part.endsWith(':')
    if (left && right) return 'center'
    if (right) return 'right'
    if (left) return 'left'
    return null
  })
}

function tables(text: string, blocked: (at: number) => boolean): Table[] {
  const found: Table[] = []
  const lines: { text: string; from: number; to: number }[] = []
  let at = 0
  for (const line of text.split('\n')) {
    lines.push({ text: line, from: at, to: at + line.length })
    at += line.length + 1
  }

  for (let index = 0; index < lines.length - 1; index++) {
    const head = lines[index]!
    const rule = lines[index + 1]!
    if (blocked(head.from) || !head.text.includes('|')) continue
    if (/^\s*>/.test(head.text) || !rule.text.includes('|')) continue

    const align = alignments(rule.text)
    if (!align) continue
    const header = cells(head.text)
    if (header.length !== align.length) continue

    const rows: string[][] = []
    let end = rule.to
    let cursor = index + 2
    for (; cursor < lines.length; cursor++) {
      const row = lines[cursor]!
      if (!row.text.includes('|') || !row.text.trim()) break
      rows.push(cells(row.text))
      end = row.to
    }

    found.push({ from: head.from, to: end, header, align, rows })
    index = cursor - 1
  }
  return found
}

function fences(text: string): Fence[] {
  const found: Fence[] = []
  const pattern = /^([ \t]*)(`{3,}|~{3,})([^\n]*)$/gm
  let open: { from: number; to: number; fence: string } | null = null

  for (const match of text.matchAll(pattern)) {
    const fence = match[2]!
    const from = match.index
    const to = from + match[0].length
    if (!open && fence[0] === '`' && match[3]!.includes('`')) continue
    if (!open) {
      open = { from, to, fence: fence[0]! }
      continue
    }
    if (fence[0] === open.fence) {
      found.push({
        open: { from: open.from, to: open.to },
        close: { from, to },
        owner: { from: open.from, to },
      })
      open = null
    }
  }
  if (open)
    found.push({
      open: { from: open.from, to: open.to },
      close: null,
      owner: { from: open.from, to: text.length },
    })
  return found
}

function escapes(text: string, skip: Span[]): Span[] {
  const spans: Span[] = []
  for (const match of text.matchAll(/\\[!-/:-@[-`{-~]/g)) {
    if (inside(skip, match.index)) continue
    spans.push({ from: match.index, to: match.index + 2 })
  }
  return spans
}

function codeSpans(text: string, skip: Span[]): Span[] {
  const spans: Span[] = []
  for (const match of text.matchAll(/(?<!`)(`+)(?!`)([^\n]*?)(?<!`)\1(?!`)/g)) {
    if (inside(skip, match.index)) continue
    spans.push({ from: match.index, to: match.index + match[0].length })
  }
  return spans
}

const inside = (spans: Span[], at: number) => spans.some((span) => at >= span.from && at < span.to)

export function scan(text: string): Scan {
  const markers: Marker[] = []
  const styled: Styled[] = []
  const code = fences(text)
  const codeSkip = code.map((fence) => fence.owner)
  const escaped = escapes(text, codeSkip)
  const inlineCode = codeSpans(text, [...codeSkip, ...escaped])
  const literal = escaped.filter((span) => !inside(inlineCode, span.from))
  const skip = [...codeSkip, ...inlineCode, ...literal]
  const blocked = (at: number) => inside(skip, at)

  for (const span of literal) markers.push({ from: span.from, to: span.from + 1, owner: span, inline: true })

  for (const match of text.matchAll(/^(#{1,6})[ \t]+/gm)) {
    if (blocked(match.index)) continue
    const line = lineAt(text, match.index)
    markers.push({ from: match.index, to: match.index + match[0].length, owner: line })
    styled.push({ ...line, className: `md-h${match[1]!.length}` })
  }

  for (const match of text.matchAll(/^[ \t]*(>[ \t]?)+/gm)) {
    if (blocked(match.index)) continue
    const line = lineAt(text, match.index)
    markers.push({ from: match.index, to: match.index + match[0].length, owner: line })
    styled.push({ ...line, className: 'md-quote' })
  }

  const tasks: Task[] = []
  const taskBullets = new Set<number>()
  for (const match of text.matchAll(/^([ \t]*)([-*+])([ \t]+)(\[([ xX])\][ \t]+)/gm)) {
    if (blocked(match.index)) continue
    const bullet = match.index + match[1]!.length
    const brackets = bullet + 1 + match[3]!.length
    const done = /[xX]/.test(match[5]!)
    const line = lineAt(text, match.index)
    const body = { from: match.index + match[0].length, to: line.to }

    taskBullets.add(bullet)
    tasks.push({
      box: { from: bullet, to: bullet + 1 },
      state: { from: brackets + 1, to: brackets + 2 },
      text: body,
      done,
    })
    markers.push({
      from: brackets,
      to: brackets + match[4]!.length,
      owner: line,
    })
    styled.push({
      from: bullet,
      to: bullet + 1,
      className: done ? 'md-task md-task-done' : 'md-task',
    })
    if (done && body.to > body.from) styled.push({ ...body, className: 'md-done' })
  }

  for (const match of text.matchAll(/^([ \t]*)([-*+])([ \t]+)/gm)) {
    if (blocked(match.index)) continue
    const at = match.index + match[1]!.length
    if (taskBullets.has(at)) continue
    styled.push({ from: at, to: at + 1, className: 'md-bullet' })
  }

  const claimed: Span[] = []
  for (const [pattern, className] of [
    [/(\*\*\*|___)(?=\S)([\s\S]*?\S)\1/g, 'md-strong md-emphasis'],
    [/(\*\*|__)(?=\S)([\s\S]*?\S)\1/g, 'md-strong'],
    [/(~~)(?=\S)([\s\S]*?\S)\1/g, 'md-strike'],
    [/(?<![*\w])(\*|_)(?=\S)([^\n*_]*?\S)\1(?![*\w])/g, 'md-emphasis'],
  ] as const) {
    for (const match of text.matchAll(pattern)) {
      if (blocked(match.index)) continue
      const from = match.index
      const to = from + match[0].length
      const width = match[1]!.length
      if (claimed.some((span) => from < span.to && to > span.from)) continue
      claimed.push({ from, to })
      const owner = { from, to }
      markers.push({ from, to: from + width, owner, inline: true })
      markers.push({ from: to - width, to, owner, inline: true })
      styled.push({ from: from + width, to: to - width, className })
    }
  }

  for (const span of inlineCode) {
    const ticks = /^`+/.exec(text.slice(span.from, span.to))![0].length
    markers.push({ from: span.from, to: span.from + ticks, owner: span, inline: true })
    markers.push({ from: span.to - ticks, to: span.to, owner: span, inline: true })
    styled.push({ from: span.from + ticks, to: span.to - ticks, className: 'md-code' })
  }

  for (const match of text.matchAll(/(!?)\[([^\]\n]*)\]\(([^)\n]*)\)/g)) {
    if (blocked(match.index)) continue
    const from = match.index
    const to = from + match[0].length
    const owner = { from, to }
    const open = from + match[1]!.length
    const close = open + 1 + match[2]!.length
    markers.push({ from, to: open + 1, owner, inline: true })
    markers.push({ from: close, to, owner, inline: true })
    styled.push({ from: open + 1, to: close, className: 'md-link' })
  }

  for (const match of text.matchAll(/\[\[([^\]\n]+)\]\]/g)) {
    if (blocked(match.index)) continue
    const from = match.index
    const to = from + match[0].length
    const owner = { from, to }
    const bar = match[1]!.indexOf('|')
    markers.push({ from, to: from + 2, owner, inline: true })
    markers.push({ from: to - 2, to, owner, inline: true })
    if (bar >= 0) markers.push({ from: from + 2, to: from + 3 + bar, owner, inline: true })
    styled.push({ from: from + 2, to: to - 2, className: 'md-wikilink' })
  }

  for (const fence of code) {
    const body = {
      from: fence.open.to + 1,
      to: fence.close ? fence.close.from : fence.owner.to,
    }
    if (body.to > body.from) styled.push({ ...body, className: 'md-fence' })
  }

  const blocks: MathSpan[] = []
  for (const span of findMath(text)) {
    if (blocked(span.from)) continue
    if (span.block) blocks.push(span)
    else styled.push({ from: span.from, to: span.to, className: 'md-math-inline' })
  }

  return { markers, styled, blocks, fences: code, tasks, tables: tables(text, blocked) }
}

function lineAt(text: string, at: number): Span {
  const from = text.lastIndexOf('\n', at - 1) + 1
  const end = text.indexOf('\n', at)
  return { from, to: end < 0 ? text.length : end }
}

export function revealed(owner: Span, cursors: Span[], inline = false): boolean {
  return inline
    ? cursors.some((cursor) => cursor.from < owner.to && cursor.to > owner.from)
    : cursors.some((cursor) => cursor.from <= owner.to && cursor.to >= owner.from)
}
