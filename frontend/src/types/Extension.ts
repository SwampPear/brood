export type ExtensionSource = 'builtin' | 'user' | 'project'

export type ExtensionPermission = 'docs:read' | 'docs:write' | 'tabs' | 'events' | 'file'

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

export interface Extension {
  source: ExtensionSource
  name: string
  title: string
  permissions: ExtensionPermission[]
  views: ExtensionView[]
  files?: ExtensionFileHandler[]
  baseUrl: string
  error?: string
}
