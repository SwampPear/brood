import { scan, type Span, type Styled } from './Scan'

const INLINE = /^md-(strong|emphasis|strike|code|link|wikilink|math-inline)/

interface Run {
  text: string
  className: string
}

export function renderInline(source: string): DocumentFragment {
  const found = scan(source)
  const hidden = found.markers.filter((marker) => marker.inline)
  const styled = found.styled.filter((style) => INLINE.test(style.className))
  const fragment = document.createDocumentFragment()

  for (const run of runs(source, hidden, styled)) {
    if (!run.className) {
      fragment.appendChild(document.createTextNode(run.text))
      continue
    }
    const span = document.createElement('span')
    span.className = run.className
    span.textContent = run.text
    fragment.appendChild(span)
  }
  return fragment
}

function runs(source: string, hidden: Span[], styled: Styled[]): Run[] {
  const out: Run[] = []
  for (let at = 0; at < source.length; at++) {
    if (hidden.some((span) => at >= span.from && at < span.to)) continue
    const className = styled
      .filter((style) => at >= style.from && at < style.to)
      .map((style) => style.className)
      .join(' ')
    const last = out[out.length - 1]
    if (last && last.className === className) last.text += source.charAt(at)
    else out.push({ text: source.charAt(at), className })
  }
  return out
}
