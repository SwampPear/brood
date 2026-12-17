'use client'

import { Failure } from '@/components/core/form/Failure'
import { Editor } from '@/components/editor/Editor'
import { ExtensionFileView } from '@/components/extensions/ExtensionFileView'
import { FileHandlerOffer } from '@/components/extensions/FileHandlerOffer'
import { useDocText } from '@/hooks/doc/useDocText'
import { useExtensionGrant } from '@/hooks/extensions/useExtensionGrant'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRef } from '@/types/Doc'
import { isImagePath } from '@/utils/core/Path'
import { fileHandlingOf, type FileHandling } from '@/utils/extensions/FileHandlers'
import { ImageView } from './ImageView'

interface TextProps extends DocRef {
  project: string
  text: string
  onChange: (text: string) => void
}

export function DocView(props: DocRef & { project: string; shown: boolean }) {
  return isImagePath(props.path) ? <ImageView {...props} /> : <TextView {...props} />
}

// The extensions listed are the open project's, so a file of another project opens as text. Until they are listed nothing is shown, so a notebook does not open as text first.
function TextView({ project, root, path, shown }: DocRef & { project: string; shown: boolean }) {
  const workspace = useWorkspace()
  const doc = useDocText({ project, root, path }, shown)
  const listed = useExtensions(project)
  const handling = workspace.active?.name === project ? fileHandlingOf(listed.extensions, path) : null
  const listing = !listed.loaded && listed.failure === null

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <Failure message={doc.refusal} className="px-3 py-1 text-xs" />
      {doc.text !== null &&
        !listing &&
        (handling ? (
          <HandledText {...handling} project={project} root={root} path={path} text={doc.text} onChange={doc.change} />
        ) : (
          <PlainText project={project} root={root} path={path} text={doc.text} onChange={doc.change} />
        ))}
    </div>
  )
}

function PlainText({ text, onChange, path }: TextProps) {
  const themeId = useWorkspace().theme.id
  return (
    <div className="min-h-0 flex-1">
      <Editor text={text} onChange={onChange} path={path} themeId={themeId} />
    </div>
  )
}

function HandledText({ extension, handler, ...file }: TextProps & FileHandling) {
  const { granted, grant } = useExtensionGrant(extension, file.project)
  if (granted === null) return null
  if (granted) return <ExtensionFileView extension={extension} handler={handler} {...file} />
  return (
    <>
      <FileHandlerOffer extension={extension} project={file.project} onAllow={grant} />
      <PlainText {...file} />
    </>
  )
}
