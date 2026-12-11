'use client'

import { useRef } from 'react'
import { AutomationsFolder } from '@/components/automations/AutomationsFolder'
import { PANEL } from '@/components/core/surface/Panel'
import { ResizeHandle } from '@/components/core/surface/ResizeHandle'
import { WorkspaceTree } from '@/components/explorer/WorkspaceTree'
import { InboxRow } from '@/components/inbox/InboxRow'
import { ProceduresFolder } from '@/components/procedures/ProceduresFolder'
import { ProjectSwitcher } from '@/components/project/ProjectSwitcher'
import { useParentSize } from '@/hooks/core/useParentSize'
import { usePersistedState } from '@/hooks/core/usePersistedState'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { cx } from '@/utils/Cx'
import { clampPanelSize, MAIN_MIN_WIDTH, panelMaxWithin, parseStoredPanelSize, SIDEBAR_WIDTH } from '@/utils/PanelSizes'

const parseStoredWidth = (stored: string | null) => parseStoredPanelSize(stored, SIDEBAR_WIDTH)

export function Sidebar() {
  const workspace = useWorkspace()
  const frame = useRef<HTMLDivElement>(null)
  const row = useParentSize(frame)
  const [width, setWidth] = usePersistedState(SIDEBAR_WIDTH.storageKey, SIDEBAR_WIDTH.initial, parseStoredWidth)
  const max = panelMaxWithin(SIDEBAR_WIDTH, row?.width ?? null, MAIN_MIN_WIDTH)
  const shownWidth = clampPanelSize(width, SIDEBAR_WIDTH.min, max)

  return (
    <div ref={frame} className="relative flex shrink-0" style={{ width: shownWidth }}>
      <aside className={cx(PANEL, 'flex min-w-0 flex-1 flex-col gap-inset overflow-hidden p-inset')}>
        <ProjectSwitcher />
        {workspace.active && <InboxRow key={`inbox:${workspace.active.name}`} project={workspace.active.name} />}
        {workspace.active && <AutomationsFolder key={`automations:${workspace.active.name}`} project={workspace.active.name} />}
        {workspace.active && <ProceduresFolder key={`procedures:${workspace.active.name}`} project={workspace.active.name} />}
        <WorkspaceTree />
      </aside>
      <ResizeHandle
        label="Resize sidebar"
        edge="right"
        size={shownWidth}
        min={SIDEBAR_WIDTH.min}
        max={max}
        onResize={setWidth}
        onReset={() => setWidth(SIDEBAR_WIDTH.initial)}
      />
    </div>
  )
}
