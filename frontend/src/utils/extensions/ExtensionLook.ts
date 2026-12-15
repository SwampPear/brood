import { isIconName } from '@/components/core/icon/Icon'
import type { Extension, ExtensionSetting } from '@/types/Extension'

export const extensionKeyOf = (extension: Pick<Extension, 'source' | 'name'>) => `${extension.source}:${extension.name}`

export const iconOf = (extension: Extension) => {
  const viewIcon = (extension.views[0] ?? extension.files?.[0])?.icon
  return viewIcon && isIconName(viewIcon) ? viewIcon : 'puzzle'
}

export const showsOf = (extension: Extension) =>
  [
    ...extension.views.map((view) => view.title),
    ...(extension.files ?? []).flatMap((handler) => handler.extensions.map((one) => `.${one} files`)),
  ].join(', ')

export const hasSettings = (extension: Extension): extension is Extension & { settings: ExtensionSetting[] } =>
  extension.error === undefined && !!extension.settings?.length
