'use client'

import { useRouter, useSearchParams } from 'next/navigation'
import { Caption } from '@/components/core/form/Caption'
import { Failure } from '@/components/core/form/Failure'
import { FormColumn } from '@/components/core/form/FormColumn'
import { Icon } from '@/components/core/icon/Icon'
import { IconButton } from '@/components/core/surface/IconButton'
import { useExtensions } from '@/hooks/extensions/useExtensions'
import { useWorkspace } from '@/hooks/workspace/useWorkspace'
import { hasSettings, iconOf, showsOf } from '@/utils/extensions/ExtensionLook'
import type { Extension } from '@/types/Extension'
import { settingsUrlOf } from '@/utils/settings/Sections'
import { ExtensionSettings } from './ExtensionSettings'
import { PanelRow, PanelTable } from './PanelTable'

const EXTENSION_PARAM = 'extension'

const keyOf = (extension: Extension) => `${extension.source}:${extension.name}`

// An extension's settings page is named in the address, so it is still open after a reload.
export function ExtensionsPanel() {
  const workspace = useWorkspace()
  const router = useRouter()
  const listed = useExtensions(workspace.active?.name ?? null)
  const openKey = useSearchParams().get(EXTENSION_PARAM)
  const showSettingsOf = (key: string | null) => router.replace(settingsUrlOf('profile', 'extensions', key ? { [EXTENSION_PARAM]: key } : {}))

  const open = listed.extensions.find((extension) => keyOf(extension) === openKey)
  if (open && hasSettings(open)) return <ExtensionSettings key={openKey} extension={open} onBack={() => showSettingsOf(null)} />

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
                key={keyOf(extension)}
                icon={<Icon name={iconOf(extension)} size={18} />}
                label={extension.title}
                hint={extension.error ?? showsOf(extension)}
                actions={
                  hasSettings(extension) && (
                    <IconButton
                      icon="settings"
                      iconSize={14}
                      label="Settings"
                      title={`${extension.title} settings`}
                      onClick={() => showSettingsOf(keyOf(extension))}
                    />
                  )
                }
              />
            ))}
          </PanelTable>
        )}
      </Caption>
    </FormColumn>
  )
}
