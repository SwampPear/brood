'use client'

import { Failure } from '@/components/core/form/Failure'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { ExtensionTab } from '@/types/Tab'
import { ExtensionView } from './ExtensionView'

const MESSAGE = 'm-auto flex max-w-[36rem] flex-col gap-2 px-6 text-xs text-ink'

interface ExtensionPaneProps {
  tab: ExtensionTab
  project: string
  active: boolean
}

// The server lists the extensions of the project open, so a tab kept for another project shows nothing until its project is open again.
export function ExtensionPane({ tab, project, active }: ExtensionPaneProps) {
  const workspace = useWorkspace()
  if (workspace.active?.name !== project) return null
  return <ProjectExtension key={project} tab={tab} project={project} active={active} />
}

function ProjectExtension({ tab, project, active }: ExtensionPaneProps) {
  const workspace = useWorkspace()
  const listed = useExtensions(project)
  if (!listed.loaded) return <Failure message={listed.failure} className="m-auto" />

  const extension = listed.extensions.find((one) => one.source === tab.source && one.name === tab.extension)
  const view = extension?.views.find((one) => one.id === tab.view)
  if (extension?.error !== undefined)
    return (
      <div className={MESSAGE}>
        <p className="m-0 font-semibold">{extension.title}</p>
        <Failure message={extension.error} />
      </div>
    )
  if (!extension || !view) {
    const projectPath = workspace.projects.find((one) => one.name === project)?.path ?? project
    const folder = tab.source === 'user' ? `extensions/${tab.extension}/ in brood's user data folder` : `${projectPath}/extensions/${tab.extension}/`
    return (
      <div className={MESSAGE}>
        <p className="m-0 font-semibold">This extension is no longer installed.</p>
        <p className="m-0 text-ink-faint">It was looked for in {folder}.</p>
      </div>
    )
  }
  return <ExtensionView extension={extension} view={view} project={project} root={tab.root} active={active} />
}
