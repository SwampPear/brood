'use client'

import { Caption } from '@/components/core/form/Caption'
import { Failure } from '@/components/core/form/Failure'
import { FormColumn } from '@/components/core/form/FormColumn'
import { Icon, isIconName } from '@/components/core/icon/Icon'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import type { Extension } from '@/types/Extension'
import { PanelRow, PanelTable } from './PanelTable'

const SOURCE_LABELS: Record<Extension['source'], string> = { builtin: 'Built in', user: 'Yours', project: 'Project' }

const iconOf = (extension: Extension) => {
  const viewIcon = (extension.views[0] ?? extension.files?.[0])?.icon
  return viewIcon && isIconName(viewIcon) ? viewIcon : 'puzzle'
}

const showsOf = (extension: Extension) =>
  [
    ...extension.views.map((view) => view.title),
    ...(extension.files ?? []).flatMap((handler) => handler.extensions.map((one) => `.${one} files`)),
  ].join(', ')

export function ExtensionsPanel() {
  const workspace = useWorkspace()
  const listed = useExtensions(workspace.active?.name ?? null)

  return (
    <FormColumn>
      <Caption
        name="Extensions"
        hint="Yours are in extensions/ in brood's settings folder and show in every project. A project's are in extensions/ at its top."
      >
        <Failure message={listed.failure} />
        {listed.loaded && listed.extensions.length === 0 && <p className="m-0 font-normal text-ink-faint">No extensions are installed.</p>}
        {listed.extensions.length > 0 && (
          <PanelTable>
            {listed.extensions.map((extension) => (
              <PanelRow
                key={`${extension.source}:${extension.name}`}
                icon={<Icon name={iconOf(extension)} size={18} />}
                label={extension.title}
                hint={extension.error ?? showsOf(extension)}
                meta={SOURCE_LABELS[extension.source]}
              />
            ))}
          </PanelTable>
        )}
      </Caption>
    </FormColumn>
  )
}
