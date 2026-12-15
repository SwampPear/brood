'use client'

import { useEffect, useRef, useState, type KeyboardEvent } from 'react'
import { IconButton } from '@/components/core/surface/IconButton'
import { ResizeHandle } from '@/components/core/surface/ResizeHandle'
import { useParentSize } from '@/hooks/core/useParentSize'
import { useTabs } from '@/hooks/tabs/useTabs'
import type { TerminalTab } from '@/types/Tab'
import { cx } from '@/utils/core/Cx'
import { PANE_MIN_HEIGHT, PANE_MIN_WIDTH } from '@/utils/core/PanelSizes'
import { endShell, forgetShell } from '@/utils/terminal/KnownShells'
import { layoutOf, placed, type PaneRect } from '@/utils/terminal/PaneLayout'
import { TerminalSession } from './TerminalSession'

const placeOf = ({ left, top, width, height }: PaneRect) => ({
  left: `${left * 100}%`,
  top: `${top * 100}%`,
  width: `${width * 100}%`,
  height: `${height * 100}%`,
})

interface TerminalPanesProps {
  tab: TerminalTab
  project: string
  active: boolean
}

// A terminal tab's shells, side by side once it is split: ⌘D puts a new one to the right of the one in focus, and ⌘⇧D one below it.
export function TerminalPanes({ tab, project, active }: TerminalPanesProps) {
  const tabs = useTabs()
  const { panes, splits } = placed(layoutOf(tab))
  const sessions = panes.map((pane) => pane.session)
  const [focused, setFocused] = useState(sessions[0]!)
  const before = useRef(sessions)
  const frame = useRef<HTMLDivElement>(null)
  const size = useParentSize(frame)

  // A pane just opened takes the keyboard, and one that goes hands it to the pane in its place.
  useEffect(() => {
    const opened = sessions.find((session) => !before.current.includes(session))
    if (opened !== undefined) setFocused(opened)
    else if (!sessions.includes(focused)) setFocused(sessions[Math.min(before.current.indexOf(focused), sessions.length - 1)]!)
    before.current = sessions
  }, [sessions.join()])

  // Caught here and not on the window, so ⌘D stays the editor's and the browser's wherever a terminal does not have the keyboard, and on the way down, before the shell takes it.
  function onKeyDown(event: KeyboardEvent) {
    if (!event.metaKey || event.ctrlKey || event.altKey || event.key.toLowerCase() !== 'd') return
    event.preventDefault()
    event.stopPropagation()
    const pane = panes.find((one) => one.session === focused)
    if (event.repeat || !pane || !size) return
    const direction = event.shiftKey ? 'down' : 'right'
    const fits = direction === 'right' ? pane.rect.width * size.width >= 2 * PANE_MIN_WIDTH : pane.rect.height * size.height >= 2 * PANE_MIN_HEIGHT
    if (fits) tabs.splitTerminal(project, tab.id, focused, direction)
  }

  return (
    <div ref={frame} className="relative min-h-0 flex-1" onKeyDownCapture={onKeyDown}>
      {panes.map(({ session, rect }, index) => (
        <div
          key={session}
          className={cx('group absolute flex flex-col border-ink/10', rect.left > 0 && 'border-l', rect.top > 0 && 'border-t')}
          style={placeOf(rect)}
          role="group"
          aria-label={`Pane ${index + 1}`}
          onFocusCapture={() => setFocused(session)}
        >
          <TerminalSession
            name={session}
            project={project}
            root={tab.root}
            terminalAgent={session === tab.id ? tab.agent : undefined}
            active={active}
            focused={session === focused}
            onExit={() => {
              forgetShell(session)
              tabs.closeTerminalPane(project, tab.id, session)
            }}
          />
          {panes.length > 1 && (
            <IconButton
              icon="close"
              iconSize={10}
              label={`Close pane ${index + 1}`}
              title="Close pane"
              className="absolute top-1 right-1 z-10 bg-raised opacity-0 group-hover:opacity-100 focus-visible:opacity-100"
              onClick={() => {
                endShell(session)
                tabs.closeTerminalPane(project, tab.id, session)
              }}
            />
          )}
        </div>
      ))}
      {size &&
        splits.map(({ path, direction, first, second }) => {
          const sideways = direction === 'right'
          const total = sideways ? (first.width + second.width) * size.width : (first.height + second.height) * size.height
          const min = sideways ? PANE_MIN_WIDTH : PANE_MIN_HEIGHT
          if (total < 2 * min) return null
          const resizeTo = (ratio: number) => tabs.resizeTerminalSplit(project, tab.id, path, ratio)
          return (
            <div key={path} className="pointer-events-none absolute *:pointer-events-auto" style={placeOf(sideways ? first : second)}>
              <ResizeHandle
                label="Resize panes"
                edge={sideways ? 'right' : 'top'}
                size={Math.round(sideways ? first.width * size.width : second.height * size.height)}
                min={min}
                max={total - min}
                onResize={(next) => resizeTo(sideways ? next / total : 1 - next / total)}
                onReset={() => resizeTo(0.5)}
              />
            </div>
          )
        })}
    </div>
  )
}
