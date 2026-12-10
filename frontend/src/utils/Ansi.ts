export interface AnsiStyle {
  color?: string
  background?: string
  bold?: boolean
  italic?: boolean
  underline?: boolean
}

export interface AnsiSegment {
  text: string
  style: AnsiStyle
}

// Mid-tones, so each reads on both a light ground and a dark one.
const BASIC = [
  '#545454',
  '#cd3131',
  '#14a35c',
  '#b58900',
  '#2472c8',
  '#bc3fbc',
  '#11a8cd',
  '#8a8a8a',
  '#767676',
  '#f14c4c',
  '#23b37b',
  '#c9a227',
  '#3b8eea',
  '#d670d6',
  '#29b8db',
  '#b0b0b0',
]

const CUBE_LEVELS = [0, 95, 135, 175, 215, 255]

const rgb = (red: number, green: number, blue: number) => `rgb(${red}, ${green}, ${blue})`

function colorOf256(index: number): string | undefined {
  if (index < 16) return BASIC[index]
  if (index < 232) {
    const cube = index - 16
    return rgb(CUBE_LEVELS[Math.floor(cube / 36)], CUBE_LEVELS[Math.floor(cube / 6) % 6], CUBE_LEVELS[cube % 6])
  }
  if (index < 256) {
    const gray = 8 + (index - 232) * 10
    return rgb(gray, gray, gray)
  }
  return undefined
}

// Reads 38;5;n or 38;2;r;g;b from codes[at], and says how many codes it took.
function extendedColor(codes: number[], at: number): { color?: string; taken: number } {
  if (codes[at + 1] === 5) return { color: colorOf256(codes[at + 2]), taken: 3 }
  if (codes[at + 1] === 2) return { color: rgb(codes[at + 2], codes[at + 3], codes[at + 4]), taken: 5 }
  return { taken: 1 }
}

function applySgr(style: AnsiStyle, codes: number[]): AnsiStyle {
  const next = { ...style }
  for (let at = 0; at < codes.length; at++) {
    const code = codes[at]
    if (code === 0) for (const key of Object.keys(next)) delete next[key as keyof AnsiStyle]
    else if (code === 1) next.bold = true
    else if (code === 3) next.italic = true
    else if (code === 4) next.underline = true
    else if (code === 22) delete next.bold
    else if (code === 23) delete next.italic
    else if (code === 24) delete next.underline
    else if (code >= 30 && code <= 37) next.color = BASIC[code - 30]
    else if (code >= 90 && code <= 97) next.color = BASIC[code - 90 + 8]
    else if (code === 39) delete next.color
    else if (code >= 40 && code <= 47) next.background = BASIC[code - 40]
    else if (code >= 100 && code <= 107) next.background = BASIC[code - 100 + 8]
    else if (code === 49) delete next.background
    else if (code === 38 || code === 48) {
      const { color, taken } = extendedColor(codes, at)
      if (color) next[code === 38 ? 'color' : 'background'] = color
      at += taken - 1
    }
  }
  return next
}

// SGR, then any other CSI sequence, an OSC sequence, or a two-character escape.
const ESCAPE = /\x1b\[([0-9;]*)m|\x1b(?:\[[0-?]*[ -/]*[@-~]|\][^\x07\x1b]*(?:\x07|\x1b\\)|[0-~])/g

// Text with colour codes in it, such as a Python traceback, as runs of one style each. Escapes other than colours are dropped.
export function ansiSegmentsOf(text: string): AnsiSegment[] {
  const segments: AnsiSegment[] = []
  let style: AnsiStyle = {}
  let from = 0
  for (const match of text.matchAll(ESCAPE)) {
    if (match.index > from) segments.push({ text: text.slice(from, match.index), style })
    if (match[1] !== undefined) style = applySgr(style, match[1] === '' ? [0] : match[1].split(';').map(Number))
    from = match.index + match[0].length
  }
  if (from < text.length) segments.push({ text: text.slice(from), style })
  return segments
}
