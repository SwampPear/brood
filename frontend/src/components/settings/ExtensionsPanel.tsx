'use client'

import { Failure } from '@/components/form/Failure'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { PanelRow, PanelTable } from './PanelTable'

export function ExtensionsPanel() {
  const { data: extensions, error } = useExtensions()
  return (
    <>
      <p className="m-0 text-fg/60">Each opens the files it lists, in place of the editor.</p>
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
