'use client'

import type { PointerEvent } from 'react'
import { Icon } from '@/components/core/icon/Icon'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import { PANEL } from '@/components/core/surface/Panel'
import { useKeyShortcut } from '@/hooks/core/useKeyShortcut'
import { useTerminals } from '@/hooks/terminal/useTerminals'
import { cx } from '@/utils/Cx'
import { panelShell } from '@/utils/KnownShells'
import { TerminalSession } from './TerminalSession'

// The shell under the main area, one per project, toggled with ⌘J. Each project's panel stays mounted once opened, so moving between projects leaves its shell attached.
// ⌘J is bound here rather than in the provider, so it works only where the panel can show.
export function TerminalPanels() {
  const terminals = useTerminals()
  useKeyShortcut('j', terminals.togglePanel)
  return Object.keys(terminals.panels).map((project) => (
    <TerminalPanel key={project} project={project} visible={project === terminals.project && terminals.panels[project] === 'open'} />
  ))
}

function TerminalPanel({ project, visible }: { project: string; visible: boolean }) {
  const terminals = useTerminals()

  function startResize(event: PointerEvent<HTMLDivElement>) {
    const startY = event.clientY
    const startHeight = terminals.panelHeight
    const handle = event.currentTarget
    handle.setPointerCapture(event.pointerId)
    const move = (moved: globalThis.PointerEvent) => terminals.resizePanel(startHeight + startY - moved.clientY)
    const stop = () => {
      handle.removeEventListener('pointermove', move)
      handle.removeEventListener('pointerup', stop)
    }
    handle.addEventListener('pointermove', move)
    handle.addEventListener('pointerup', stop)
  }

  return (
    <section
      className={cx(PANEL, 'relative flex shrink-0 flex-col overflow-hidden')}
      style={{ height: terminals.panelHeight }}
      hidden={!visible}
      aria-label="Terminal panel"
    >
      <div
        className="absolute inset-x-0 top-0 z-10 h-1 cursor-row-resize hover:bg-ink/10"
        role="separator"
        aria-orientation="horizontal"
        aria-label="Resize terminal panel"
        onPointerDown={startResize}
      />
      <header className="flex shrink-0 items-center gap-px px-inset pt-inset">
        <button
          type="button"
          className={cx(ICON_BUTTON, 'ml-0! size-row aria-pressed:bg-ink/6 aria-pressed:text-ink')}
          aria-label="Shell"
          title="Shell"
          aria-pressed
        >
          <Icon name="terminal" size={15} />
        </button>
        <button type="button" className={ICON_BUTTON} aria-label="Hide terminal" title="Hide terminal (⌘J)" onClick={terminals.hidePanel}>
          <Icon name="close" size={12} />
        </button>
      </header>
      <TerminalSession name={panelShell(project)} active={visible} onExit={() => terminals.panelExited(project)} />
    </section>
  )
}
