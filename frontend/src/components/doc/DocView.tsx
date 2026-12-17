'use client'

import { AgentView } from '@/components/agents/AgentView'
import { AutomationView } from '@/components/automations/AutomationView'
import { Editor } from '@/components/editor/Editor'
import { ExtensionFileView } from '@/components/extensions/ExtensionFileView'
import { Failure } from '@/components/form/Failure'
import { useDocText } from '@/hooks/doc/useDocText'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useTabs } from '@/hooks/tabs/useTabs'
import { useProfiles } from '@/hooks/profile/useProfiles'
import { AGENT_FILES } from '@/utils/agents/Agents'
import { AUTOMATION_FILES } from '@/utils/automations/Automations'
import { namedFileOf } from '@/utils/explorer/NamedFiles'
import { fileHandlingOf } from '@/utils/extensions/FileHandlers'
import { isImagePath } from '@/utils/file/Files'
import { themeOf } from '@/utils/profile/Themes'
import { ImageView } from './ImageView'

interface DocViewProps {
  root: string
  path: string
  shown: boolean
}

export function DocView(props: DocViewProps) {
  const { project } = useTabs()
  const agent = namedFileOf(AGENT_FILES, props.root, props.path)
  const automation = namedFileOf(AUTOMATION_FILES, props.root, props.path)
  if (agent !== null && project !== null) return <AgentView project={project} name={agent} shown={props.shown} />
  if (automation !== null && project !== null) return <AutomationView project={project} name={automation} shown={props.shown} />
  return isImagePath(props.path) ? <ImageView {...props} /> : <TextView {...props} />
}

// Nothing is drawn until the first read lands, so an empty editor never shows over a file that has text, nor until the extensions are listed, so a chart never shows as its text first.
function TextView({ root, path, shown }: DocViewProps) {
  const doc = useDocText(root, path, shown)
  const theme = themeOf(useProfiles().profile?.theme)
  const extensions = useExtensions()
  const handling = fileHandlingOf(extensions.data ?? [], path)
  const listed = extensions.data !== null || extensions.error !== null
  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <Failure message={doc.failure ?? extensions.error} className="px-3 py-1 text-xs" />
      {doc.text !== null && listed && (
        <div className="min-h-0 flex-1">
          {handling ? (
            <ExtensionFileView {...handling} root={root} path={path} text={doc.text} onChange={doc.change} theme={theme} />
          ) : (
            <Editor text={doc.text} onChange={doc.change} path={path} theme={theme} />
          )}
        </div>
      )}
    </div>
  )
}
