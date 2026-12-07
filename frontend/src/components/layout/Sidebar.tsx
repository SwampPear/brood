import { PANEL } from '@/components/core/surface/Panel'
import { WorkspaceTree } from '@/components/explorer/WorkspaceTree'
import { ProjectSwitcher } from '@/components/project/ProjectSwitcher'
import { cx } from '@/utils/Cx'

export function Sidebar() {
  return (
    <aside className={cx(PANEL, 'flex w-60 shrink-0 flex-col gap-inset overflow-hidden p-inset')}>
      <ProjectSwitcher />
      <WorkspaceTree />
    </aside>
  )
}
