export type ExtensionSource = 'builtin' | 'user' | 'project'

export type ExtensionPermission = 'docs:read' | 'docs:write' | 'tabs' | 'events' | 'file'

export type ExtensionSettings = Record<string, unknown>

export interface ExtensionView {
  id: string
  title: string
  icon: string
  entry: string
  serves: 'project' | 'checkout'
}

// A page shown in place of brood's editor for every file with one of its extensions.
export interface ExtensionFileHandler {
  extensions: string[]
  entry: string
  icon: string
}

interface SettingCommon {
  id: string
  title: string
  description?: string
}

export interface SettingOption {
  value: string
  title?: string
}

// One value the person sets for an extension, drawn by brood from its type.
export type ExtensionSetting = SettingCommon &
  (
    | { type: 'boolean'; default: boolean }
    | { type: 'string'; default: string }
    | { type: 'number'; default: number; min: number; max: number }
    | { type: 'choice'; default: string; options: SettingOption[] }
  )

export interface Extension {
  source: ExtensionSource
  name: string
  title: string
  permissions: ExtensionPermission[]
  views: ExtensionView[]
  files?: ExtensionFileHandler[]
  settings?: ExtensionSetting[]
  baseUrl: string
  error?: string
}
