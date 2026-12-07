'use client'

import { useEffect, useRef, useState, type PointerEvent } from 'react'
import { Icon, type IconName } from '@/components/core/icon/Icon'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import { PANEL } from '@/components/core/surface/Panel'
import { useKeyShortcut } from '@/hooks/core/useKeyShortcut'
import { useTerminals } from '@/hooks/terminal/useTerminals'
import { AGENTS } from '@/utils/Agents'
import { cx } from '@/utils/Cx'
import { isShellExpected } from '@/utils/KnownShells'
import { PANEL_KINDS, panelShellOf, type PanelKind } from '@/utils/PanelShells'
import { TerminalSession } from './TerminalSession'

const KIND_BUTTONS: Record<PanelKind, { label: string; icon: IconName }> = { shell: { label: 'Shell', icon: 'terminal' }, ...AGENTS }

// ⌘J is bound here rather than in the provider, so it works only where the panel can show. Each project's panel stays mounted once opened, so moving between projects leaves its shell attached.
export function TerminalPanels() {
  const terminals = useTerminals()
  useKeyShortcut('j', terminals.togglePanel)
  return Object.keys(terminals.panels).map((project) => (
    <TerminalPanel
      key={terminals.panelShells[project]}
      project={project}
      shell={terminals.panelShells[project]}
      visible={project === terminals.project && terminals.panels[project] === 'open'}
    />
  ))
}

function TerminalPanel({ project, shell, visible }: { project: string; shell: string; visible: boolean }) {
  const terminals = useTerminals()
  const [kind, setKind] = useState<PanelKind>('shell')
  // An agent starts the first time its button is picked, not when the panel opens: nobody wants one started behind their back because they wanted a shell.
  const [live, setLive] = useState<PanelKind[]>(['shell'])
  // And attaches only once it has been seen in a visible panel, so what it replays lands in a terminal that is measured.
  const shown = useRef(new Set<PanelKind>())
  if (visible) shown.current.add(kind)

  // Shells outlast the page, so a panel coming back puts up the agents that were running in it. Read after mount, since the server render has no store.
  useEffect(() => {
    const running = PANEL_KINDS.filter((candidate) => isShellExpected(panelShellOf(shell, candidate)))
    if (running.length) setLive((current) => [...new Set([...current, ...running])])
  }, [shell])

  useEffect(() => {
    if (!live.length) terminals.panelExited(project)
    else if (!live.includes(kind)) setKind(live[0]!)
  }, [live, kind])

  const pick = (picked: PanelKind) => {
    setLive((current) => (current.includes(picked) ? current : [...current, picked]))
    setKind(picked)
  }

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
        {PANEL_KINDS.map((candidate) => {
          const { label, icon } = KIND_BUTTONS[candidate]
          return (
            <button
              key={candidate}
              type="button"
              className={cx(ICON_BUTTON, 'ml-0! size-row aria-pressed:bg-ink/6 aria-pressed:text-ink')}
              aria-label={label}
              title={label}
              aria-pressed={kind === candidate}
              onClick={() => pick(candidate)}
            >
              <Icon name={icon} size={15} />
            </button>
          )
        })}
        <button type="button" className={ICON_BUTTON} aria-label="Hide terminal" title="Hide terminal (⌘J)" onClick={terminals.hidePanel}>
          <Icon name="close" size={12} />
        </button>
      </header>
      {PANEL_KINDS.filter((candidate) => live.includes(candidate) && shown.current.has(candidate)).map((candidate) => (
        <TerminalSession
          key={candidate}
          name={panelShellOf(shell, candidate)}
          project={project}
          agent={candidate === 'shell' ? undefined : candidate}
          active={visible && kind === candidate}
          onExit={() => setLive((current) => current.filter((running) => running !== candidate))}
        />
      ))}
    </section>
  )
}
