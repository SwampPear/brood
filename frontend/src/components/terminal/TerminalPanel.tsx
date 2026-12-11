'use client'

import { useEffect, useRef, useState } from 'react'
import { Icon, type IconName } from '@/components/core/icon/Icon'
import { ICON_BUTTON } from '@/components/core/surface/IconButton'
import { PANEL } from '@/components/core/surface/Panel'
import { ResizeHandle } from '@/components/core/surface/ResizeHandle'
import { useKeyShortcut } from '@/hooks/core/useKeyShortcut'
import { useParentSize } from '@/hooks/core/useParentSize'
import { useTerminals } from '@/hooks/terminal/useTerminals'
import { cx } from '@/utils/core/Cx'
import { isShellExpected } from '@/utils/terminal/KnownShells'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRoot } from '@/types/Doc'
import { checkoutsOf, panelKindsOf, panelShellOf, type PanelKind } from '@/utils/terminal/PanelShells'
import { clampPanelSize, MAIN_MIN_HEIGHT, panelMaxWithin, TERMINAL_HEIGHT } from '@/utils/core/PanelSizes'
import { terminalAgentLookOf } from './TerminalAgentLooks'
import { TerminalSession } from './TerminalSession'

const lookOf = (kind: PanelKind): { label: string; icon: IconName } =>
  kind === 'shell' ? { label: 'Shell', icon: 'terminal' } : terminalAgentLookOf(kind)

// ⌘J is bound here rather than in the provider, so it works only where the panel can show. Each checkout's panel stays mounted once opened, so moving between checkouts and projects leaves its shell attached.
export function TerminalPanels() {
  const terminals = useTerminals()
  useKeyShortcut('j', terminals.togglePanel)
  return Object.keys(terminals.panels).flatMap((scope) =>
    checkoutsOf(terminals.panels, scope).flatMap(([root, state]) => {
      const shell = terminals.panelShells[scope]?.[root]
      if (shell === undefined) return []
      return [
        <TerminalPanel
          key={shell}
          scope={scope}
          root={root}
          shell={shell}
          visible={scope === terminals.scope && root === terminals.root && state === 'open'}
        />,
      ]
    }),
  )
}

function TerminalPanel({ scope, root, shell, visible }: { scope: string; root: DocRoot; shell: string; visible: boolean }) {
  const terminals = useTerminals()
  const kinds = panelKindsOf(useWorkspace().terminalAgents.map((terminalAgent) => terminalAgent.id))
  const [kind, setKind] = useState<PanelKind>('shell')
  // An agent starts the first time its button is picked, not when the panel opens: nobody wants one started behind their back because they wanted a shell.
  const [live, setLive] = useState<PanelKind[]>(['shell'])
  // And attaches only once it has been seen in a visible panel, so what it replays lands in a terminal that is measured.
  const shown = useRef(new Set<PanelKind>())
  if (visible) shown.current.add(kind)

  // Shells outlast the page, so a panel coming back puts up the agents that were running in it. Read after mount, since the server render has no store.
  useEffect(() => {
    const running = kinds.filter((candidate) => isShellExpected(panelShellOf(shell, candidate)))
    if (running.length) setLive((current) => [...new Set([...current, ...running])])
  }, [shell, kinds.join()])

  useEffect(() => {
    if (!live.length) terminals.panelExited(scope, root)
    else if (!live.includes(kind)) setKind(live[0]!)
  }, [live, kind])

  const pick = (picked: PanelKind) => {
    setLive((current) => (current.includes(picked) ? current : [...current, picked]))
    setKind(picked)
  }

  const frame = useRef<HTMLDivElement>(null)
  const column = useParentSize(frame)
  const maxHeight = panelMaxWithin(TERMINAL_HEIGHT, column?.height ?? null, MAIN_MIN_HEIGHT)
  const shownHeight = clampPanelSize(terminals.panelHeight, TERMINAL_HEIGHT.min, maxHeight)

  return (
    <div ref={frame} className="relative flex shrink-0" style={{ height: shownHeight }} hidden={!visible}>
      <ResizeHandle
        label="Resize terminal panel"
        edge="top"
        size={shownHeight}
        min={TERMINAL_HEIGHT.min}
        max={maxHeight}
        onResize={terminals.resizePanel}
        onReset={() => terminals.resizePanel(TERMINAL_HEIGHT.initial)}
      />
      <section className={cx(PANEL, 'flex min-w-0 flex-1 flex-col overflow-hidden')} aria-label="Terminal panel">
        <header className="flex shrink-0 items-center gap-px px-inset pt-inset">
          {kinds.map((candidate) => {
            const { label, icon } = lookOf(candidate)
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
        {kinds
          .filter((candidate) => live.includes(candidate) && shown.current.has(candidate))
          .map((candidate) => (
            <TerminalSession
              key={candidate}
              name={panelShellOf(shell, candidate)}
              project={scope}
              root={root}
              terminalAgent={candidate === 'shell' ? undefined : candidate}
              active={visible && kind === candidate}
              onExit={() => setLive((current) => current.filter((running) => running !== candidate))}
            />
          ))}
      </section>
    </div>
  )
}
