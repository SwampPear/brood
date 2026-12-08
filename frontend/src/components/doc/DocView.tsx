'use client'

import { Editor } from '@/components/editor/Editor'
import { useDocText } from '@/hooks/doc/useDocText'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { DocRef } from '@/types/Doc'
import { SAND } from '@/utils/Themes'

export function DocView({ project, root, path, shown }: DocRef & { project: string; shown: boolean }) {
  const themeId = useWorkspace().profile?.theme ?? SAND.id
  const doc = useDocText({ project, root, path }, shown)

  return (
    <div className="flex min-h-0 flex-1 flex-col">
      {doc.refusal && (
        <p className="m-0 px-3 py-1 text-xs text-danger" role="alert">
          {doc.refusal}
        </p>
      )}
      {doc.text !== null && (
        <div className="min-h-0 flex-1">
          <Editor text={doc.text} onChange={doc.change} path={path} themeId={themeId} />
        </div>
      )}
    </div>
  )
}
