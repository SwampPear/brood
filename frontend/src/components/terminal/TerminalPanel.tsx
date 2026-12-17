'use client'

import { useRef } from 'react'
import { Container } from '@/components/core/Container'
import { ICON_BUTTON } from '@/components/core/IconButton'
import { ResizeHandle } from '@/components/core/ResizeHandle'
import { Icon } from '@/components/icon/Icon'
import { useKeyShortcut } from '@/hooks/core/useKeyShortcut'
import { useParentSize } from '@/hooks/core/useParentSize'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { usePanels } from '@/hooks/terminal/usePanels'
import type { Panel } from '@/types/Panel'
import { clamp } from '@/utils/core/Numbers'
import { PANEL_KINDS, panelLookOf } from '@/utils/terminal/Panels'
import { TerminalView } from './TerminalView'

const INITIAL_HEIGHT = 260
const MIN_HEIGHT = 120
const KEPT_ABOVE = 200 // The tab strip and about eight lines of editor.

const parseHeight = (stored: string | null) => {
  const height = Number(stored)
  return height >= MIN_HEIGHT ? height : INITIAL_HEIGHT
}

// The bottom terminal of the checkout on show, shown and hidden with ⌘J.
export function TerminalPanel() {
  const { project, panel, toggle } = usePanels()
  useKeyShortcut('j', toggle)
  // Keyed by the project and the checkout, so each one's shells are its own.
  return project !== null && panel && <OpenPanel key={`${project} ${panel.root}`} project={project} panel={panel} />
}

function OpenPanel({ project, panel }: { project: string; panel: Panel }) {
  const panels = usePanels()
  const [height, setHeight] = usePersistedState('brood.panelHeight', INITIAL_HEIGHT, parseHeight)
  const frame = useRef<HTMLDivElement>(null)
  const column = useParentSize(frame)
  const maxHeight = column ? column.height - KEPT_ABOVE : Infinity
  const shownHeight = clamp(height, MIN_HEIGHT, maxHeight)

  // A shell attaches the first time it is on show, so what it replays lands in a terminal that is measured, and stays attached while it is hidden.
  const seen = useRef(new Set<string>())
  const shown = panel.open ? panel.sessions[panel.kind] : undefined
  if (shown) seen.current.add(shown)

  return (
    <div ref={frame} className="relative flex shrink-0" style={{ height: shownHeight }} hidden={!panel.open}>
      <ResizeHandle
        label="Resize terminal panel"
        edge="top"
        size={shownHeight}
        min={MIN_HEIGHT}
        max={maxHeight}
        onResize={setHeight}
        onReset={() => setHeight(INITIAL_HEIGHT)}
      />
      <Container className="flex flex-1 flex-col" role="region" aria-label="Terminal panel">
        <header className="flex shrink-0 items-center gap-px p-inset pb-0">
          {PANEL_KINDS.map((kind) => {
            const { label, icon } = panelLookOf(kind)
            return (
              <button
                key={kind}
                type="button"
                className={`${ICON_BUTTON} size-row aria-pressed:bg-fg/6 aria-pressed:text-fg`}
                aria-label={label}
                title={label}
                aria-pressed={kind === panel.kind}
                onClick={() => panels.pick(kind)}
              >
                <Icon name={icon} size={14} />
              </button>
            )
          })}
          <button type="button" className={`${ICON_BUTTON} ml-auto`} aria-label="Hide terminal" title="Hide terminal (⌘J)" onClick={panels.toggle}>
            <Icon name="close" size={12} />
          </button>
        </header>
        {PANEL_KINDS.map((kind) => {
          const session = panel.sessions[kind]
          if (session === undefined || !seen.current.has(session)) return null
          return (
            <div key={session} className="flex min-h-0 flex-1 flex-col" hidden={kind !== panel.kind}>
              <TerminalView
                session={session}
                project={project}
                root={panel.root}
                agent={kind === 'shell' ? undefined : kind}
                focused={session === shown}
                onExit={() => panels.shellGone(project, panel.root, session)}
              />
            </div>
          )
        })}
      </Container>
    </div>
  )
}
