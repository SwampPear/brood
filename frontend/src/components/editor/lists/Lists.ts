export interface Point {
  line: number
  column: number
}

export interface Region {
  start: Point
  end: Point
}

export interface Edit extends Region {
  text: string
}

export const INDENT = '    '

const LIST = /^([>\s]*)(([*+-] |(\d+)([.)] ))(?:\[(.)\] )?)?/

const BREAK = /^\s*(?:> |#{1,6} |([-_*])(\s*\1){2,}\s*$|~~~|```)/

const LEAD = /^[\s>]+/

const LEVELS = /^(?:\t| {4})*/

interface Prefix {
  all: string
  indent: string
  marker: string
  lead: string
  number: string
  delimiter: string
  box: string
}

function prefixOf(line: string): Prefix {
  const found = LIST.exec(line) ?? []
  return {
    all: found[0] ?? '',
    indent: found[1] ?? '',
    marker: found[2] ?? '',
    lead: found[3] ?? '',
    number: found[4] ?? '',
    delimiter: found[5] ?? '',
    box: found[6] ?? '',
  }
}

function at(line: number, from: number, to: number, text: string): Edit {
  return { start: { line, column: from }, end: { line, column: to }, text }
}

export function continueList(lines: string[], carets: Point[]): Edit[] | null {
  const edits: Edit[] = []
  for (const caret of carets) {
    const edit = enter(lines, caret)
    if (!edit) return null
    edits.push(edit)
  }
  return edits.length ? edits : null
}

function enter(lines: string[], caret: Point): Edit | null {
  const line = lines[caret.line]
  if (line === undefined) return null

  let found = prefixOf(line)
  if (!found.all || caret.column < found.all.length) return null
  if (!found.marker && !found.indent) return null

  if (!found.marker) {
    for (let above = caret.line - 1; above >= 0; above--) {
      const other = prefixOf(lines[above] ?? '')
      if (other.marker && other.all.length === found.all.length) {
        found = other
        break
      }
      if (other.all.length < found.all.length) break
    }
  }

  if (!line.slice(found.all.length).trim()) return finish(found, caret)
  if (!found.marker) return at(caret.line, caret.column, caret.column, `\n${found.indent}`)

  let next = found.lead
  if (found.number) next = String(parseInt(found.number, 10) + 1) + found.delimiter
  if (found.box) next += '[ ] '

  const rest = prefixOf(line.slice(caret.column))
  if (rest.lead) next = ''

  const to = caret.column + rest.indent.length
  return at(caret.line, caret.column, to, `\n${found.indent}${next}`)
}

function finish(found: Prefix, caret: Point): Edit | null {
  const { line } = caret
  const { indent } = found
  if (!indent) return at(line, 0, caret.column, '')

  if (indent.includes('>')) return found.marker ? at(line, indent.length, caret.column, '') : null

  if (indent.endsWith('\t')) return at(line, indent.length - 1, indent.length, '')

  let spaces = 0
  while (spaces < INDENT.length && indent[indent.length - spaces - 1] === ' ') spaces++
  return at(line, indent.length - spaces, indent.length, '')
}

export function hangingNewline(lines: string[], carets: Point[]): Edit[] | null {
  const edits: Edit[] = []
  for (const caret of carets) {
    const line = lines[caret.line]
    if (line === undefined) return null
    const found = prefixOf(line)
    if (!found.all || caret.column < found.all.length) return null
    const hang = found.marker.replace(/\t/g, INDENT).replace(/./g, ' ')
    edits.push(at(caret.line, caret.column, caret.column, `\n${found.indent}${hang}`))
  }
  return edits.length ? edits : null
}

export function indent(lines: string[], regions: Region[]): Edit[] {
  return each(lines, regions, (line, number) => {
    const lead = LEAD.exec(line)?.[0] ?? ''
    const quote = lead.lastIndexOf('>')
    const column = quote < 0 ? 0 : quote + (lead[quote + 1] === ' ' ? 2 : 1)
    return at(number, column, column, INDENT)
  })
}

export function outdent(lines: string[], regions: Region[]): Edit[] {
  return each(lines, regions, (line, number) => {
    const lead = LEAD.exec(line)?.[0] ?? ''
    if (!lead) return null

    const first = lead.indexOf('>')
    if (first > 0) return at(number, 0, first, '')
    if (lead === '> ') return null

    let quote = lead.lastIndexOf('>')
    if (quote >= 0 && lead[quote + 1] === ' ') quote += 1
    const from = quote + 1
    const space = lead.slice(from)
    if (!space) return null

    const shorter = ' '.repeat(Math.max(0, columns(space) - INDENT.length))
    let same = 0
    while (same < space.length && space[same] === shorter[same]) same++
    return at(number, from + same, lead.length, shorter.slice(same))
  })
}

function each(lines: string[], regions: Region[], run: (line: string, number: number) => Edit | null): Edit[] {
  const edits: Edit[] = []
  const done = new Set<number>()
  for (const region of regions) {
    const last = region.end.line > region.start.line && region.end.column === 0 ? region.end.line - 1 : region.end.line
    for (let number = region.start.line; number <= last; number++) {
      const line = lines[number]
      if (line === undefined || done.has(number)) continue
      done.add(number)
      const edit = run(line, number)
      if (edit) edits.push(edit)
    }
  }
  return edits
}

function columns(text: string): number {
  let width = 0
  for (const char of text) width = char === '\t' ? width + INDENT.length - (width % INDENT.length) : width + 1
  return width
}

function quotesOf(indent: string): number {
  return (indent.match(/>/g) ?? []).length
}

function depthOf(indent: string): number {
  const quoted = /^>(?:\t| {4})* ?/.exec(indent)?.[0] ?? ''
  const rest = indent.slice(quoted.length)
  return levels(quoted) + levels(LEVELS.exec(rest)?.[0] ?? '')
}

function levels(eaten: string): number {
  return (eaten.match(/\t| {4}/g) ?? []).length
}

export function renumber(lines: string[], touched: number[]): Edit[] {
  const edits: Edit[] = []
  const done = new Set<number>()

  for (const start of [...new Set(touched)].sort((a, b) => a - b)) {
    const line = lines[start]
    if (line === undefined || done.has(start)) continue

    const found = prefixOf(line)
    if (!found.number) continue
    done.add(start)

    const depth = depthOf(found.indent)
    const quotes = quotesOf(found.indent)
    const above = previous(lines, start, depth, quotes)
    let count = above === null ? parseInt(found.number, 10) : above + 1
    if (String(count) !== found.number) edits.push(number(start, found, count))

    let blank = false
    for (let below = start + 1; below < lines.length && !done.has(below); below++) {
      const text = lines[below] ?? ''
      if (!text) {
        blank = true
        continue
      }
      const other = prefixOf(text)
      if (!other.all) {
        if (blank || BREAK.test(text)) break
        blank = true
        continue
      }
      if (other.indent && !other.marker) continue
      const deeper = depthOf(other.indent)
      if (deeper === depth && quotesOf(other.indent) === quotes) {
        if (!other.number) break
        count += 1
        done.add(below)
        if (String(count) === other.number) break
        edits.push(number(below, other, count))
      }
      if (deeper < depth) break
    }
  }
  return edits
}

function number(line: number, found: Prefix, count: number): Edit {
  const from = found.indent.length
  return at(line, from, from + found.number.length, String(count))
}

function previous(lines: string[], start: number, depth: number, quotes: number): number | null {
  let blank = false
  for (let above = start - 1; above >= 0; above--) {
    const text = lines[above] ?? ''
    const found = prefixOf(text)

    if (!text || text === found.indent) {
      if (quotes > quotesOf(found.indent) || blank) break
      continue
    }
    if (!found.all) {
      if (quotes || BREAK.test(text)) break
      blank = true
      continue
    }
    if (!found.marker) {
      blank = true
      continue
    }

    const deeper = depthOf(found.indent)
    const quoted = quotesOf(found.indent)
    if (deeper === depth && quoted === quotes) return found.number ? parseInt(found.number, 10) : null
    if (deeper < depth || quoted < quotes) break
  }
  return null
}
