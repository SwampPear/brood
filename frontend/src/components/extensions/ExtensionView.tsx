'use client'

import type { ReactNode } from 'react'
import { broodApi } from '@/api/BroodApi'
import { useExtensionBridge } from '@/hooks/extensions/useExtensionBridge'
import { useExtensionGrant } from '@/hooks/extensions/useExtensionGrant'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRoot } from '@/types/Doc'
import type { Extension, ExtensionView as View } from '@/types/Extension'
import { extensionKeyOf } from '@/utils/extensions/ExtensionLook'
import { ExtensionGrant } from './ExtensionGrant'

interface ExtensionViewProps {
  extension: Extension
  view: View
  project: string
  root?: DocRoot
  active: boolean
}

// A pane of a project not open is left empty: the tree and its events are the open project's, and the grant was given for this one.
export function ExtensionView({ extension, view, project, root }: ExtensionViewProps): ReactNode {
  const workspace = useWorkspace()
  const tabs = useTabs()
  const { granted, grant } = useExtensionGrant(extension, project)
  const { frameRef } = useExtensionBridge(granted ? extension.permissions : [], {
    project,
    root,
    theme: workspace.theme.scheme,
    colors: workspace.theme.colors,
    source: extension.source,
    extension: extension.name,
    view: view.id,
    api: broodApi,
    openDoc: tabs.openDoc,
  })

  if (workspace.active?.name !== project || granted === null) return null
  if (!granted) return <ExtensionGrant extension={extension} project={project} onAllow={grant} />
  return (
    // A change in the extension's folder mounts a new frame rather than reloading this one, which the bridge would take for the page going somewhere else.
    <iframe
      key={workspace.extensionReloads[extensionKeyOf(extension)] ?? 0}
      ref={frameRef}
      sandbox="allow-scripts"
      title={view.title}
      src={broodApi.extensionFileUrl(extension, view.entry)}
      className="min-h-0 w-full flex-1 border-0"
    />
  )
}
