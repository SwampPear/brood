'use client'

import { Failure } from '@/components/core/form/Failure'
import { Editor } from '@/components/editor/Editor'
import { NotebookView } from '@/components/notebook/NotebookView'
import { useDocText } from '@/hooks/doc/useDocText'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRef } from '@/types/Doc'
import { extensionOf, isImagePath } from '@/utils/core/Path'
import { SAND } from '@/utils/core/Themes'
import { ImageView } from './ImageView'

export function DocView(props: DocRef & { project: string; shown: boolean }) {
  return isImagePath(props.path) ? <ImageView {...props} /> : <TextView {...props} />
}

function TextView({ project, root, path, shown }: DocRef & { project: string; shown: boolean }) {
  const themeId = useWorkspace().profile?.theme ?? SAND.id
  const doc = useDocText({ project, root, path }, shown)

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      <Failure message={doc.refusal} className="px-3 py-1 text-xs" />
      {doc.text !== null &&
        (extensionOf(path) === 'ipynb' ? (
          <NotebookView project={project} root={root} text={doc.text} onChange={doc.change} path={path} themeId={themeId} />
        ) : (
          <div className="min-h-0 flex-1">
            <Editor text={doc.text} onChange={doc.change} path={path} themeId={themeId} />
          </div>
        ))}
    </div>
  )
}
