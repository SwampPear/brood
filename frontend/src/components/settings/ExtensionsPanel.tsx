'use client'

import { Failure } from '@/components/form/Failure'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { PanelRow, PanelTable } from './PanelTable'

export function ExtensionsPanel() {
  const { data: extensions, error } = useExtensions()
  return (
    <>
      <p className="m-0 text-fg/60">
        Extensions open certain file types in their own view instead of the editor. Each one lists the file types it handles.
      </p>
      <Failure message={error} />
      {extensions?.length === 0 && <p className="m-0 text-fg-faint">No extensions are installed.</p>}
      {extensions && extensions.length > 0 && (
        <PanelTable label="Extensions">
          {extensions.map(({ name, files }) => (
            <PanelRow
              key={name}
              icon="puzzle"
              label={name}
              hint={files.flatMap((handler) => handler.extensions.map((extension) => `.${extension}`)).join(' ')}
            />
          ))}
        </PanelTable>
      )}
    </>
  )
}
